<#
.SYNOPSIS
    Runs the Simverse Incident Response WayFoundry workflow interactively with granular
    real-time trace output (HTTP requests/responses, PAN-OS XML, Cisco IOS SSH commands/output,
    LLM prompts/responses, and WayFoundry lifecycle events) and prompts to approve or deny
    each pending workflow gate and governed tool action.

.EXAMPLE
    .\docs\examples\simverse-incident-response\run-interactive.ps1
    .\docs\examples\simverse-incident-response\run-interactive.ps1 -FullBodies
    .\docs\examples\simverse-incident-response\run-interactive.ps1 -InputFile input-monitor.json
    .\docs\examples\simverse-incident-response\run-interactive.ps1 -Environment openai -Principal bob-ic -TraceFile .\simops-trace.jsonl
#>
[CmdletBinding()]
param(
    [string]$InputFile = "input.json",
    [string]$Graph = "simops/orchestrator/incident-response/v1",
    [string]$Environment = "",
    [string]$Principal = "bob-ic",
    [string]$PrincipalClass = "approver",
    [string]$WayfoundryBin = "",
    [string]$TraceFile = "",
    [switch]$FullBodies,
    [switch]$NoWorkflowEvents
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$RepoDir = $PSScriptRoot

# Locate wayfoundry binary automatically if not explicitly provided.
if ([string]::IsNullOrWhiteSpace($WayfoundryBin)) {
    $candidates = @(
        (Join-Path $RepoDir "..\..\..\wayfoundry\wayfoundry.exe"),
        (Join-Path $RepoDir "..\..\..\wayfoundry.exe"),
        "wayfoundry.exe",
        "wayfoundry"
    )
    foreach ($c in $candidates) {
        if (Test-Path -LiteralPath $c) {
            $WayfoundryBin = (Resolve-Path -LiteralPath $c).Path
            break
        }
        $cmd = Get-Command $c -ErrorAction SilentlyContinue
        if ($cmd) {
            $WayfoundryBin = $cmd.Source
            break
        }
    }
}
if ([string]::IsNullOrWhiteSpace($WayfoundryBin)) {
    throw "Could not find wayfoundry binary. Build it first or pass -WayfoundryBin."
}

# Prepare JSONL trace file for wire-level HTTP, PAN-OS, SSH, and LLM tracing.
$cleanupTrace = $false
if ([string]::IsNullOrWhiteSpace($TraceFile)) {
    $TraceFile = Join-Path ([System.IO.Path]::GetTempPath()) ("wf-simops-trace-" + [guid]::NewGuid().ToString("N") + ".jsonl")
    $cleanupTrace = $true
} elseif (Test-Path -LiteralPath $TraceFile) {
    Clear-Content -LiteralPath $TraceFile
}
$prevTraceEnv = $env:WAYFOUNDRY_TRACE_FILE
$env:WAYFOUNDRY_TRACE_FILE = $TraceFile
$script:TraceLinesRead = 0
$script:LastEventSeq = 0

function Format-BodyText {
    param(
        [string]$Text,
        [int]$MaxLen = 600
    )
    if ([string]::IsNullOrWhiteSpace($Text)) {
        return ""
    }
    $formatted = $Text.Trim()
    # Pretty-print JSON payloads when valid.
    if (($formatted.StartsWith("{") -and $formatted.EndsWith("}")) -or ($formatted.StartsWith("[") -and $formatted.EndsWith("]"))) {
        try {
            $formatted = ($formatted | ConvertFrom-Json | ConvertTo-Json -Depth 10)
        } catch {
            # Leave raw text if not strictly parseable by ConvertFrom-Json.
        }
    }
    if (-not $FullBodies -and $formatted.Length -gt $MaxLen) {
        return $formatted.Substring(0, $MaxLen) + "`n... [truncated; pass -FullBodies to view all $($formatted.Length) chars]"
    }
    return $formatted
}

function Write-IndentedBlock {
    param(
        [string]$Text,
        [string]$Prefix = "    ",
        [ConsoleColor]$Color = "Gray"
    )
    if ([string]::IsNullOrWhiteSpace($Text)) { return }
    foreach ($line in ($Text -split "`r?`n")) {
        Write-Host ("{0}{1}" -f $Prefix, $line) -ForegroundColor $Color
    }
}

function Show-NewWireTraces {
    if (-not (Test-Path -LiteralPath $TraceFile)) {
        return
    }
    $lines = @(Get-Content -LiteralPath $TraceFile -ErrorAction SilentlyContinue)
    if ($lines.Count -le $script:TraceLinesRead) {
        return
    }

    Write-Host ""
    Write-Host ("--- WIRE / DEVICE / LLM TRACE ({0} new) ---" -f ($lines.Count - $script:TraceLinesRead)) -ForegroundColor DarkCyan

    for ($i = $script:TraceLinesRead; $i -lt $lines.Count; $i++) {
        $raw = $lines[$i]
        if ([string]::IsNullOrWhiteSpace($raw)) { continue }
        try {
            $e = $raw | ConvertFrom-Json
        } catch {
            continue
        }

        switch ($e.kind) {
            "http" {
                $statusColor = if ($e.error -or ($e.status_code -ge 400)) { "Red" } else { "Green" }
                $statusText = if ($e.error) { "ERR: $($e.error)" } else { "HTTP $($e.status_code)" }
                $twinLabel = if ($e.twin) { $e.twin.ToUpperInvariant() } else { "HTTP" }
                Write-Host ("  [HTTP:{0}] {1} {2} -> {3} ({4}ms)" -f $twinLabel, $e.method, $e.url, $statusText, $e.duration_ms) -ForegroundColor $statusColor
                if ($e.PSObject.Properties.Match("request_headers").Count -gt 0 -and $null -ne $e.request_headers) {
                    $hdrPairs = @()
                    foreach ($p in $e.request_headers.PSObject.Properties) {
                        $hdrPairs += ("{0}={1}" -f $p.Name, $p.Value)
                    }
                    if ($hdrPairs.Count -gt 0) {
                        Write-Host ("    Headers : {0}" -f ($hdrPairs -join "; ")) -ForegroundColor DarkGray
                    }
                }
                if ($e.PSObject.Properties.Match("request_body").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.request_body)) {
                    Write-Host "    Req Body:" -ForegroundColor DarkCyan
                    Write-IndentedBlock -Text (Format-BodyText -Text $e.request_body -MaxLen 500) -Prefix "      " -Color Gray
                }
                if ($e.PSObject.Properties.Match("response_body").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.response_body)) {
                    Write-Host "    Res Body:" -ForegroundColor DarkGreen
                    Write-IndentedBlock -Text (Format-BodyText -Text $e.response_body -MaxLen 500) -Prefix "      " -Color DarkGray
                }
            }
            "ssh" {
                $sshColor = if ($e.error) { "Red" } else { "Blue" }
                $twinLabel = if ($e.twin) { $e.twin.ToUpperInvariant() } else { "SSH" }
                Write-Host ("  [SSH:{0}] {1} $ {2} ({3}ms)" -f $twinLabel, $e.host, $e.command, $e.duration_ms) -ForegroundColor $sshColor
                if ($e.PSObject.Properties.Match("output").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.output)) {
                    Write-Host "    Device Output:" -ForegroundColor DarkCyan
                    Write-IndentedBlock -Text (Format-BodyText -Text $e.output -MaxLen 800) -Prefix "      " -Color Gray
                }
                if ($e.PSObject.Properties.Match("error").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.error)) {
                    Write-Host ("    SSH Error: {0}" -f $e.error) -ForegroundColor Red
                }
            }
            "llm" {
                $llmColor = if ($e.error) { "Red" } else { "Magenta" }
                $tokInfo = ""
                $hasIn = $e.PSObject.Properties.Match("input_tokens").Count -gt 0 -and $null -ne $e.input_tokens
                $hasOut = $e.PSObject.Properties.Match("output_tokens").Count -gt 0 -and $null -ne $e.output_tokens
                if ($hasIn -or $hasOut) {
                    $tokInfo = (" | tokens in={0} out={1}" -f $e.input_tokens, $e.output_tokens)
                }
                Write-Host ("  [LLM:{0}/{1}] model={2} attempt={3} ({4}ms{5})" -f $e.driver, $e.provider_key, $e.provider_model, $e.attempt, $e.duration_ms, $tokInfo) -ForegroundColor $llmColor
                if ($e.PSObject.Properties.Match("endpoint").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.endpoint)) {
                    Write-Host ("    Endpoint: {0}" -f $e.endpoint) -ForegroundColor DarkGray
                }
                if ($e.PSObject.Properties.Match("prompt").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.prompt)) {
                    Write-Host "    >>> Prompt Sent:" -ForegroundColor Cyan
                    Write-IndentedBlock -Text (Format-BodyText -Text $e.prompt -MaxLen 1200) -Prefix "      " -Color White
                }
                if ($e.PSObject.Properties.Match("response_json").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.response_json)) {
                    Write-Host "    <<< Structured Response:" -ForegroundColor Green
                    Write-IndentedBlock -Text (Format-BodyText -Text $e.response_json -MaxLen 1200) -Prefix "      " -Color Green
                }
                if ($e.PSObject.Properties.Match("error").Count -gt 0 -and -not [string]::IsNullOrWhiteSpace($e.error)) {
                    Write-Host ("    LLM Error: {0}" -f $e.error) -ForegroundColor Red
                }
            }
        }
    }
    $script:TraceLinesRead = $lines.Count
}

function Show-NewWorkflowEvents {
    param([object[]]$Events)
    if ($NoWorkflowEvents -or $null -eq $Events -or $Events.Count -eq 0) {
        return
    }
    $newEvs = @($Events | Where-Object { $_.sequence -gt $script:LastEventSeq })
    if ($newEvs.Count -eq 0) {
        return
    }

    Write-Host ""
    Write-Host ("--- WAYFOUNDRY EVENTS (#{0}..#{1}) ---" -f $newEvs[0].sequence, $newEvs[-1].sequence) -ForegroundColor DarkYellow
    foreach ($ev in $newEvs) {
        $seq = $ev.sequence
        $type = $ev.type
        $data = $ev.data
        switch ($type) {
            "node.value_recorded" {
                Write-Host ("  #{0} [DETERMINISM] recorded {1} key={2} digest={3}" -f $seq, $data.kind, $data.key, $data.value_digest.Substring(0, [Math]::Min(18, $data.value_digest.Length))) -ForegroundColor DarkGray
            }
            "tool.authorization_decided" {
                $col = if ($data.decision -eq "allowed") { "DarkGreen" } else { "Red" }
                $scopes = if ($data.resource_scopes) { ($data.resource_scopes -join ", ") } else { "" }
                Write-Host ("  #{0} [POLICY] {1} tool={2} rule={3} scopes=[{4}]" -f $seq, $data.decision.ToUpperInvariant(), $ev.execution.tool_id, $data.matched_rule_id, $scopes) -ForegroundColor $col
            }
            "edge.traversed" {
                if ($data.on -eq "route") {
                    Write-Host ("  #{0} [ROUTER] route={1} -> {2}" -f $seq, $data.route_key, $data.to) -ForegroundColor Cyan
                }
            }
            "effect.reconciliation_started" {
                Write-Host ("  #{0} [RECONCILE] verifying external state for tool={1}" -f $seq, $ev.execution.tool_id) -ForegroundColor Yellow
            }
            "effect.reconciliation_completed" {
                Write-Host ("  #{0} [RECONCILE] result={1} tool={2}" -f $seq, $data.status, $ev.execution.tool_id) -ForegroundColor Green
            }
            "artifact.committed" {
                Write-Host ("  #{0} [ARTIFACT] committed id={1} digest={2}" -f $seq, $data.artifact_id, $data.digest) -ForegroundColor Cyan
            }
            "approval.requested" {
                Write-Host ("  #{0} [GATE] approval requested rule={1} node={2}" -f $seq, $data.matched_rule_id, $ev.execution.node_id) -ForegroundColor Yellow
            }
            "approval.decided" {
                Write-Host ("  #{0} [GATE] approval {1} by {2} ({3})" -f $seq, $data.status, $data.principal.principal_id, $data.reason) -ForegroundColor Green
            }
        }
        $script:LastEventSeq = $seq
    }
}

function Invoke-WayfoundryJson {
    param([string[]]$Arguments)

    $prevPref = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $stdout = & $WayfoundryBin @Arguments
        $code = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $prevPref
    }

    $text = ($stdout -join "`n").Trim()
    if ([string]::IsNullOrWhiteSpace($text)) {
        throw "wayfoundry exited with code $code and produced no JSON output. Args: $($Arguments -join ' ')"
    }
    try {
        $parsed = $text | ConvertFrom-Json
    } catch {
        Write-Host $text -ForegroundColor Yellow
        throw "Failed to parse JSON from wayfoundry (exit $code): $_"
    }
    return [PSCustomObject]@{
        ExitCode = $code
        Data     = $parsed
    }
}

function Show-ApprovalCard {
    param(
        [Parameter(Mandatory)]$Approval,
        [int]$Index,
        [int]$Total
    )

    $prop = $Approval.proposal
    $effects = if ($prop.effects) { ($prop.effects -join ", ") } else { "none" }
    $scopes = if ($prop.resource_scopes) { ($prop.resource_scopes -join ", ") } else { "none" }

    Write-Host ""
    Write-Host ("=" * 78) -ForegroundColor Cyan
    Write-Host (" PENDING APPROVAL ({0} of {1})" -f $Index, $Total) -ForegroundColor Cyan
    Write-Host ("=" * 78) -ForegroundColor Cyan
    Write-Host (" Approval ID   : {0}" -f $Approval.approval_id)
    Write-Host (" Node          : {0}" -f $Approval.requested_by.node_id)
    Write-Host (" Tool          : {0}" -f $prop.tool_id)
    Write-Host (" Effects       : {0}" -f $effects) -ForegroundColor Yellow
    Write-Host (" Scopes        : {0}" -f $scopes)
    Write-Host (" Policy Rule   : {0}" -f $Approval.matched_rule_id)
    Write-Host (" Summary       : {0}" -f $prop.summary) -ForegroundColor White
    Write-Host (" Binding Digest: {0}" -f $Approval.binding_digest) -ForegroundColor DarkGray
    if ($null -ne $prop.preview) {
        Write-Host " Preview:" -ForegroundColor Green
        $previewJson = $prop.preview | ConvertTo-Json -Depth 10
        Write-IndentedBlock -Text $previewJson -Prefix "   " -Color Gray
    }
    Write-Host ("-" * 78) -ForegroundColor DarkCyan
}

function Get-PendingApprovals {
    param([string]$RunID)
    $listArgs = @("approvals", "list", "--repo", $RepoDir, "--run", $RunID)
    if (-not [string]::IsNullOrWhiteSpace($Environment)) {
        $listArgs += @("--environment", $Environment)
    }
    $res = Invoke-WayfoundryJson -Arguments $listArgs
    if ($null -eq $res.Data) {
        return @()
    }
    return @($res.Data | Where-Object { $_.status -eq "pending" })
}

try {
    # 1. Start the workflow run.
    Write-Host ""
    Write-Host "Starting WayFoundry run..." -ForegroundColor Cyan
    Write-Host "  Binary : $WayfoundryBin" -ForegroundColor DarkGray
    Write-Host "  Graph  : $Graph" -ForegroundColor DarkGray
    Write-Host "  Input  : $InputFile" -ForegroundColor DarkGray
    Write-Host "  Trace  : $TraceFile" -ForegroundColor DarkGray
    if (-not [string]::IsNullOrWhiteSpace($Environment)) {
        Write-Host "  Env    : $Environment" -ForegroundColor DarkGray
    }

    $runArgs = @("run", $Graph, "--repo", $RepoDir, "--input", $InputFile, "--wait", "--events")
    if (-not [string]::IsNullOrWhiteSpace($Environment)) {
        $runArgs += @("--environment", $Environment)
    }

    $startRes = Invoke-WayfoundryJson -Arguments $runArgs
    $run = $startRes.Data
    $runID = $run.run_id
    $status = $run.status

    Show-NewWireTraces
    if ($run.PSObject.Properties.Match("events").Count -gt 0) {
        Show-NewWorkflowEvents -Events @($run.events)
    }

    Write-Host ""
    Write-Host ("Run started: {0}  (status={1}, events={2})" -f $runID, $status, $run.event_count) -ForegroundColor White

    # 2. Interactive approval loop.
    while ($status -eq "waiting_approval") {
        $pending = @(Get-PendingApprovals -RunID $runID)
        if ($pending.Count -eq 0) {
            Write-Host "No pending approvals found; exiting approval loop." -ForegroundColor Yellow
            break
        }

        if ($pending.Count -gt 1) {
            Write-Host ""
            Write-Host ("Notice: {0} concurrent pending approvals in this stage (branch-level checkpointing active)." -f $pending.Count) -ForegroundColor Magenta
        }

        $handledAny = $false
        for ($i = 0; $i -lt $pending.Count; $i++) {
            $ap = $pending[$i]
            Show-ApprovalCard -Approval $ap -Index ($i + 1) -Total $pending.Count

            $choice = ""
            while ($choice -notin @("a", "d", "s", "q")) {
                $raw = Read-Host "Action: [A]pprove / [D]eny / [S]kip / [Q]uit"
                $choice = $raw.Trim().ToLowerInvariant()
            }

            if ($choice -eq "q") {
                Write-Host "Leaving run paused in waiting_approval (run_id=$runID). Resume anytime via CLI." -ForegroundColor Yellow
                exit 0
            }
            if ($choice -eq "s") {
                Write-Host "Skipped approval $($ap.approval_id)." -ForegroundColor DarkYellow
                continue
            }

            $subcmd = if ($choice -eq "a") { "approve" } else { "reject" }
            $defaultReason = if ($choice -eq "a") { "Approved via interactive script" } else { "Denied via interactive script" }
            $reasonInput = Read-Host "Reason (press Enter for '$defaultReason')"
            $reason = if ([string]::IsNullOrWhiteSpace($reasonInput)) { $defaultReason } else { $reasonInput.Trim() }

            # Resume immediately after deciding so settled branches checkpoint right away.
            $decideArgs = @(
                "approvals", $subcmd, $ap.approval_id,
                "--repo", $RepoDir,
                "--principal", $Principal,
                "--principal-class", $PrincipalClass,
                "--binding-digest", $ap.binding_digest,
                "--reason", $reason,
                "--resume",
                "--events"
            )
            if (-not [string]::IsNullOrWhiteSpace($Environment)) {
                $decideArgs += @("--environment", $Environment)
            }

            Write-Host ("Submitting {0} and resuming..." -f $subcmd) -ForegroundColor Cyan
            $decRes = Invoke-WayfoundryJson -Arguments $decideArgs
            $handledAny = $true

            Show-NewWireTraces
            if ($null -ne $decRes.Data.run) {
                $run = $decRes.Data.run
                $status = $run.status
                if ($run.PSObject.Properties.Match("events").Count -gt 0) {
                    Show-NewWorkflowEvents -Events @($run.events)
                }
                Write-Host ("Decision recorded ({0}) -> run status={1}, events={2}" -f $subcmd, $status, $run.event_count) -ForegroundColor Green
            }
            # Refresh pending list from authoritative store on next iteration.
            break
        }

        if (-not $handledAny) {
            Write-Host "All pending approvals were skipped. Run remains paused in waiting_approval (run_id=$runID)." -ForegroundColor Yellow
            exit 0
        }
    }

    # 3. Print final run summary.
    Write-Host ""
    Write-Host ("=" * 78) -ForegroundColor Cyan
    $statusColor = if ($status -eq "succeeded") { "Green" } elseif ($status -eq "failed") { "Red" } else { "Yellow" }
    Write-Host (" FINAL RUN STATUS: {0}" -f $status.ToUpperInvariant()) -ForegroundColor $statusColor
    Write-Host (" Run ID          : {0}" -f $runID)
    Write-Host (" Events          : {0}" -f $run.event_count)
    Write-Host ("=" * 78) -ForegroundColor Cyan

    if ($run.PSObject.Properties.Match("output").Count -gt 0 -and $null -ne $run.output) {
        Write-Host "Output:" -ForegroundColor Green
        $run.output | ConvertTo-Json -Depth 10
    }
    if ($run.PSObject.Properties.Match("failure").Count -gt 0 -and $null -ne $run.failure) {
        Write-Host "Failure:" -ForegroundColor Red
        $run.failure | ConvertTo-Json -Depth 10
    }

    Write-Host ""
    Write-Host "Inspect this run visually in wayfoundry-ui:" -ForegroundColor DarkGray
    Write-Host "  go -C wayfoundry-ui run ./cmd/wayfoundry-ui serve --repo ..\docs\examples\simverse-incident-response" -ForegroundColor Gray
    if (-not $cleanupTrace) {
        Write-Host ("Raw JSONL trace saved to: {0}" -f $TraceFile) -ForegroundColor DarkGray
    }
} finally {
    $env:WAYFOUNDRY_TRACE_FILE = $prevTraceEnv
    if ($cleanupTrace -and (Test-Path -LiteralPath $TraceFile)) {
        Remove-Item -LiteralPath $TraceFile -Force -ErrorAction SilentlyContinue
    }
}

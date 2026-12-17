package postalert

type Input struct {
	Channel string `json:"channel"`
	Message string `json:"message"`
}

type PreviewData struct {
	Channel string `json:"channel"`
	Message string `json:"message"`
}

type Output struct {
	Channel string `json:"channel"`
	TS      string `json:"ts"`
	Posted  bool   `json:"posted"`
}

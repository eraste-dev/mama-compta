package speech

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"strings"
)

// request construit l'envoi multipart attendu par l'API de transcription.
func (o *OpenAICompatible) request(ctx context.Context, audio Audio) (*http.Request, error) {
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	if err := o.fill(form, audio); err != nil {
		return nil, err
	}
	url := strings.TrimRight(o.settings.BaseURL, "/") + "/audio/transcriptions"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", form.FormDataContentType())
	if o.settings.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+o.settings.APIKey)
	}
	return request, nil
}

func (o *OpenAICompatible) fill(form *multipart.Writer, audio Audio) error {
	_, extension, _ := strings.Cut(audio.Type, "/")
	file, err := form.CreateFormFile("file", "audio."+extension)
	if err != nil {
		return err
	}
	if _, err := file.Write(audio.Data); err != nil {
		return err
	}
	// verbose_json : les segments portent le score de confiance lu pour FR-016.
	fields := map[string]string{
		"model": o.settings.Model, "language": language, "response_format": "verbose_json",
	}
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			return err
		}
	}
	return form.Close()
}

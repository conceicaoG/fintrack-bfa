package despesas

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type FinTrackClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewFinTrackClient(baseURL string) *FinTrackClient {
	return &FinTrackClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *FinTrackClient) CriarDespesa(
	request CriarDespesaAPIRequest,
) (*DespesaResponse, error) {

	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf(
			"erro ao converter request para JSON: %w",
			err,
		)
	}

	url := c.baseURL + "/despesas"

	req, err := http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"erro ao criar requisição para API FinTrack: %w",
			err,
		)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(
			"erro ao chamar API FinTrack: %w",
			err,
		)
	}
	defer resp.Body.Close()

	respostaBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf(
			"erro ao ler resposta da API FinTrack: %w",
			err,
		)
	}

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {

		return nil, fmt.Errorf(
			"API FinTrack retornou status %d: %s",
			resp.StatusCode,
			string(respostaBody),
		)
	}

	var resposta DespesaResponse

	if err := json.Unmarshal(
		respostaBody,
		&resposta,
	); err != nil {
		return nil, fmt.Errorf(
			"erro ao converter resposta da API FinTrack: %w",
			err,
		)
	}

	return &resposta, nil
}

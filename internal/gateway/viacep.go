package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/eduardohermesneto/gcloudrun/internal/entity"
)

type ViaCEPGateway struct {
	BaseURL string
}

type viaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	UF          string `json:"uf"`
	Erro        bool   `json:"erro"`
}

func NewViaCEPGateway() *ViaCEPGateway {
	return &ViaCEPGateway{
		BaseURL: "https://viacep.com.br/ws",
	}
}

func (g *ViaCEPGateway) GetLocation(cep string) (*entity.Location, error) {
	url := fmt.Sprintf("%s/%s/json", g.BaseURL, cep)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, entity.ErrZipcodeNotFound
	}

	var result viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.Erro {
		return nil, entity.ErrZipcodeNotFound
	}

	return &entity.Location{
		CEP:        result.Cep,
		City:       result.Localidade,
		State:      result.UF,
		Localidade: result.Localidade,
	}, nil
}


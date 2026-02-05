package snils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type SnilsRequest struct {
	LastName    string
	FirstName   string
	Patronymic  string
	BirthDate   string
	SnilsNumber string

	PhpSessID string
	EsID      string
}

type SnilsResponse struct {
	Error    int     `json:"error"`
	ErrorMsg *string `json:"errorMsg"`
	Data     struct {
		IsValid bool `json:"isValid"`
		Errors  []struct {
			Code    int    `json:"int"`
			Message string `json:"message"`
			Field   string `json:"field"`
		} `json:"errors"`
	} `json:"data"`
}

func Get(client *http.Client, sr SnilsRequest) (*SnilsResponse, error) {
	payload := url.Values{}
	payload.Set("userData[nameLast]", sr.LastName)
	payload.Set("userData[nameFirst]", sr.FirstName)
	payload.Set("userData[patronymic]", sr.Patronymic)
	payload.Set("userData[birthDate]", sr.BirthDate)
	payload.Set("userData[snils]", sr.SnilsNumber)
	payload.Set("simpleCheck", "true")

	req, err := http.NewRequest(http.MethodPost, "https://es.pfrf.ru/api/service_checkSnils", strings.NewReader(payload.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:147.0) Gecko/20100101 Firefox/147.0")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://es.pfrf.ru")
	req.Header.Set("DNT", "1")
	req.Header.Set("Sec-GPC", "1")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Referer", "https://es.pfrf.ru/checkSnils/")
	req.Header.Set("Cookie", fmt.Sprintf("PHPSESSID=%s; esid=%s", sr.PhpSessID, sr.EsID))
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Priority", "u=0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyText, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var r SnilsResponse
	err = json.Unmarshal(bodyText, &r)
	if err != nil {
		return nil, err
	}

	return &r, nil
}

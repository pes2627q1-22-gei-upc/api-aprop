package talaia_client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"api-aprop/internal/clients"
	"api-aprop/internal/models/event_model"
)

const talaiaDateLayout = "2006-01-02T15:04:05.000Z"

type TalaiaClient struct {
	httpClient *http.Client
	baseURL    string
	appToken   string
}

func NewTalaiaClient(httpClient *http.Client, baseURL string, appToken string) *TalaiaClient {
	return &TalaiaClient{
		httpClient: httpClient,
		baseURL:    baseURL,
		appToken:   appToken,
	}
}

func (c *TalaiaClient) FetchEvents(ctx context.Context, from time.Time, until time.Time) (map[string]event_model.Event, error) {
	url := fmt.Sprintf("%s/esdeveniments?des_de=%s&fins_a=%s", c.baseURL, from.Format("2006-01-02"), until.Format("2006-01-02"))

	resp, err := clients.MakeRequest(ctx, c.httpClient, http.MethodGet, url, "X-API-Key", c.appToken, nil, "talaia")
	if err != nil {
		return map[string]event_model.Event{}, err
	}
	defer resp.Body.Close()

	var response struct {
		Data []map[string]any `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode talaia response: %w", err)
	}
	body := response.Data

	events := make(map[string]event_model.Event)
	for _, val := range body {
		k, v := mapEvent(val)
		events[k] = v
	}
	return events, nil
}

func mapEvent(val map[string]any) (string, event_model.Event) {
	var e event_model.Event
	var tmp string
	var tmpfloat float64

	id, _ := val["id"].(string)

	e.Title, _ = val["nom"].(string)
	if tmp, ok := val["inici"].(string); ok && tmp != "" {
		date, err := parseTalaiaTime(tmp)
		if err == nil {
			e.StartDate = &date
		}
	}
	if tmp, ok := val["fi"].(string); ok && tmp != "" {
		date, err := parseTalaiaTime(tmp)
		if err == nil {
			e.EndDate = &date
		}
	}
	e.Description, _ = val["descripcio"].(string)

	ubicacio, _ := val["ubicacio"].(map[string]any)
	e.Place, _ = ubicacio["nom"].(string)
	tmpfloat, _ = ubicacio["latitud"].(float64)
	e.Latitude = float32(tmpfloat)
	tmpfloat, _ = ubicacio["longitud"].(float64)
	e.Longitude = float32(tmpfloat)

	tmp, _ = val["tipus"].(string)
	e.Categories = []string{"talaia:ambits/astronomic", fmt.Sprintf("talaia:categories/%s", tmp)}

	tmp, ok := val["maxim"].(string)
	if ok && tmp != "" {
		maxim, err := parseTalaiaTime(tmp)
		if err == nil {
			e.Schedule = fmt.Sprintf("Moment màxim: %d de %s %d, %s UTC", maxim.Day(), toMonth(int(maxim.Month())), maxim.Year(), toTime(maxim.Hour(), maxim.Minute()))
		}
	}

	return id, e
}

func parseTalaiaTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, talaiaDateLayout, "2006-01-02T15:04:05", time.DateOnly} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported talaia timestamp %q", s)
}

func toMonth(m int) string {
	switch m {
	case 1:
		return "Gener"
	case 2:
		return "Febrer"
	case 3:
		return "Març"
	case 4:
		return "Abril"
	case 5:
		return "Maig"
	case 6:
		return "Juny"
	case 7:
		return "Juliol"
	case 8:
		return "Agost"
	case 9:
		return "Setembre"
	case 10:
		return "Octubre"
	case 11:
		return "Novembre"
	case 12:
		return "Desembre"
	}
	return "Error"
}

func toTime(h int, m int) string {
	return fmt.Sprintf("%02d:%02d", h, m)
}

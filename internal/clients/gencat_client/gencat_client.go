package gencat_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients"
	"api-aprop/internal/models/event_model"
)

const gencatDateLayout = "2006-01-02T15:04:05.000"

type GencatClient struct {
	httpClient *http.Client
	baseURL    string
	appToken   string
}

func NewGencatClient(httpClient *http.Client, baseURL string, appToken string) *GencatClient {
	return &GencatClient{
		httpClient: httpClient,
		baseURL:    baseURL,
		appToken:   appToken,
	}
}

type queryPage struct {
	PageNumber int `json:"pageNumber"`
	PageSize   int `json:"pageSize"`
}

type queryRequest struct {
	Query string    `json:"query"`
	Page  queryPage `json:"page"`
}

func (c *GencatClient) FetchEvents(ctx context.Context, pageNumber int, pageSize int) ([]event_model.Event, error) {
	today := time.Now()
	query := fmt.Sprintf("SELECT * WHERE data_fi IS NULL OR data_fi >= '%s' ORDER BY data_fi ASC NULLS LAST", today.Format("2006-01-02"))
	jsonBody, err := json.Marshal(queryRequest{
		Query: query,
		Page: queryPage{
			PageNumber: pageNumber,
			PageSize:   pageSize,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("encode gencat query: %w", err)
	}

	resp, err := clients.MakeRequest(ctx, c.httpClient, http.MethodPost, c.baseURL, "X-App-Token", c.appToken, bytes.NewReader(jsonBody), "gencat")
	if err != nil {
		return []event_model.Event{}, err
	}
	defer resp.Body.Close()

	var body []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode gencat response: %w", err)
	}

	events := make([]event_model.Event, 0, len(body))
	for _, val := range body {
		events = append(events, mapEvent(val))
	}
	return events, nil
}

// mapEvent converts a raw row of the gencat dataset into an Event.
func mapEvent(val map[string]any) event_model.Event {
	var e event_model.Event
	var tmp string

	if v, ok := val["codi"].(string); ok {
		e.Code, _ = strconv.ParseInt(v, 10, 64)
	}

	if v, ok := val["longitud"].(string); ok {
		f, _ := strconv.ParseFloat(v, 32)
		e.Longitude = float32(f)
	}
	if v, ok := val["latitud"].(string); ok {
		f, _ := strconv.ParseFloat(v, 32)
		e.Latitude = float32(f)
	}

	tmp, _ = val["tags_categor_es"].(string)
	if tmp != "" {
		e.Categories = strings.Split(tmp, ",")
	}
	tmp, _ = val["tags_mbits"].(string)
	if tmp != "" {
		tmp2 := strings.Split(tmp, ",")
		e.Categories = append(e.Categories, tmp2...)
	}

	e.Title, _ = val["denominaci"].(string)
	e.Subtitle, _ = val["subt_tol"].(string)
	e.Schedule, _ = val["horari"].(string)
	e.Tickets, _ = val["entrades"].(string)
	e.URL, _ = val["url"].(string)
	e.TicketsURL, _ = val["linkbotoentrades"].(string)
	e.Description, _ = val["descripcio"].(string)
	tmp, _ = val["gratuita"].(string)
	switch tmp {
	case "Sí":
		e.Free = pgtype.Bool{Bool: true, Valid: true}
	case "No":
		e.Free = pgtype.Bool{Bool: false, Valid: true}
	}
	tmp, _ = val["permanent"].(string)
	switch tmp {
	case "Sí":
		e.Permanent = pgtype.Bool{Bool: true, Valid: true}
	case "No":
		e.Permanent = pgtype.Bool{Bool: false, Valid: true}
	}
	e.RelatedURLs, _ = val["enlla_os"].(string)

	tmp, _ = val["enllac1_nom"].(string)
	tmp2, _ := val["enllac2_nom"].(string)
	tmp3, _ := val["enllac3_nom"].(string)

	if tmp != "" {
		e.URLnames = tmp
	}
	if tmp2 != "" {
		e.URLnames = fmt.Sprintf("%s,%s", e.URLnames, tmp2)
	}
	if tmp3 != "" {
		e.URLnames = fmt.Sprintf("%s,%s", e.URLnames, tmp3)
	}

	e.Modality, _ = val["modalitat"].(string)
	switch e.Modality {
	case "Presencial":
		e.Modality = "Face-to-Face"
	case "Virtual":
		e.Modality = "Online"
	case "Presencial i virtual":
		e.Modality = "Online and Face-to-Face"
	}
	e.Place, _ = val["espai"].(string)
	e.PostalCode, _ = val["codi_postal"].(string)
	e.Address, _ = val["adre_a"].(string)
	municipi, _ := val["municipi"].(string)
	localitat, _ := val["localitat"].(string)
	comarca, _ := val["comarca"].(string)
	e.Municipality = event_model.ResolveGencatMunicipality(municipi, localitat, comarca)
	e.Region = comarca

	e.Images, _ = val["imatges"].(string)

	e.Videos, _ = val["v_deos"].(string)
	e.Email, _ = val["email"].(string)

	e.Phone, _ = val["tel_fon"].(string)
	e.ActivityURL, _ = val["urlactivitat"].(string)

	if tmp, ok := val["data_inici"].(string); ok && tmp != "" {
		startDate, err := parseGencatTime(tmp)
		if err != nil {
			log.Printf("parse start date %q: %v", tmp, err)
		}
		e.StartDate = startDate
	}

	if tmp, ok := val["data_fi"].(string); ok && tmp != "" {
		endDate, err := parseGencatTime(tmp)
		if err != nil {
			log.Printf("parse end date %q: %v", tmp, err)
		}
		e.EndDate = endDate
	}

	return e
}

func parseGencatTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, gencatDateLayout, "2006-01-02T15:04:05", time.DateOnly} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported gencat timestamp %q", s)
}

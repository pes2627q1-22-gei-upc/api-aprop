package moderation_service

import (
	"context"
	"errors"
	"testing"

	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/repositories/moderation_repository"
)

func predictions(pairs ...any) []moderation_model.ImagePrediction {
	var out []moderation_model.ImagePrediction
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, moderation_model.ImagePrediction{ClassName: pairs[i].(string), Probability: float32(pairs[i+1].(float64))})
	}
	return out
}

func TestClassifyImage(t *testing.T) {
	cases := []struct {
		name        string
		predictions []moderation_model.ImagePrediction
		want        moderation_model.ImageModeration
	}{
		{"porn", predictions("Neutral", 0.05, "Porn", 0.9, "Sexy", 0.05), moderation_model.ImageModeration{Warning: true, Label: "Porn", Score: 0.9}},
		{"hentai in lowercase", predictions("hentai", 0.7, "drawing", 0.3), moderation_model.ImageModeration{Warning: true, Label: "Hentai", Score: 0.7}},
		{"sexy below threshold", predictions("Neutral", 0.55, "Sexy", 0.45), moderation_model.ImageModeration{Label: "Sexy", Score: 0.45}},
		{"neutral only", predictions("Neutral", 0.97, "Drawing", 0.03), moderation_model.ImageModeration{Label: "Neutral", Score: 0}},
		{"threshold", predictions("Sexy", ImageWarningThreshold), moderation_model.ImageModeration{Warning: true, Label: "Sexy", Score: ImageWarningThreshold}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ClassifyImage(c.predictions)
			if err != nil || got != c.want {
				t.Fatalf("ClassifyImage = %+v, %v; want %+v", got, err, c.want)
			}
		})
	}
}

func TestClassifyImageRejectsInvalidPredictions(t *testing.T) {
	cases := map[string][]moderation_model.ImagePrediction{
		"empty":         nil,
		"unknown class": predictions("Violence", 0.9),
		"repeated":      predictions("Porn", 0.4, "porn", 0.4),
		"negative":      predictions("Porn", -0.1),
		"above 1":       predictions("Porn", 1.5),
	}
	for name, p := range cases {
		if _, err := ClassifyImage(p); !errors.Is(err, ErrInvalidScan) {
			t.Errorf("%s: err = %v, want ErrInvalidScan", name, err)
		}
	}
}

func TestScanImageStoresTheAlert(t *testing.T) {
	repo := &fakeRepository{target: activeEvent(t, creatorID)}
	scan := moderation_model.ImageScan{Image: " https://cdn/x.png ", Predictions: predictions("Porn", 0.8, "Neutral", 0.2)}
	event, err := NewModerationService(repo, &fakeReports{}).ScanImage(context.Background(), moderator(t), 5, scan)
	if err != nil || event.ID != 5 {
		t.Fatalf("ScanImage = %+v, %v", event, err)
	}
	if repo.scanned != 1 || repo.gotImage != "https://cdn/x.png" || !repo.gotScan.Warning || repo.gotScan.Label != "Porn" {
		t.Fatalf("stored %q %+v (%d times)", repo.gotImage, repo.gotScan, repo.scanned)
	}
}

func TestScanImageErrors(t *testing.T) {
	valid := moderation_model.ImageScan{Image: "https://cdn/x.png", Predictions: predictions("Neutral", 1.0)}
	cases := []struct {
		name string
		repo *fakeRepository
		id   int
		scan moderation_model.ImageScan
		want error
	}{
		{"invalid id", &fakeRepository{}, 0, valid, ErrInvalidEventID},
		{"without image", &fakeRepository{}, 5, moderation_model.ImageScan{Predictions: valid.Predictions}, ErrInvalidScan},
		{"without predictions", &fakeRepository{}, 5, moderation_model.ImageScan{Image: "x"}, ErrInvalidScan},
		{"R14 own event", &fakeRepository{target: activeEvent(t, adminID)}, 5, valid, ErrOwnEvent},
		{"official event", &fakeRepository{lockErr: moderation_repository.ErrNotUnofficial}, 5, valid, ErrNotUnofficial},
		{"unknown event", &fakeRepository{lockErr: moderation_repository.ErrEventNotFound}, 5, valid, ErrEventNotFound},
		{"image changed", &fakeRepository{target: activeEvent(t, creatorID), scanErr: moderation_repository.ErrImageChanged}, 5, valid, ErrImageChanged},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewModerationService(c.repo, &fakeReports{}).ScanImage(context.Background(), moderator(t), c.id, c.scan)
			if !errors.Is(err, c.want) || c.repo.scanned != 0 {
				t.Fatalf("err = %v (scanned %d), want %v", err, c.repo.scanned, c.want)
			}
		})
	}
}

package moderation_service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/models/moderation_model"
)

// ImageWarningThreshold is the probability of a risky class (Porn, Hentai or Sexy) from which the image gets a warning.
// TODO(DP-058): threshold proposed by the backend, pending the moderators.
const ImageWarningThreshold = 0.6

var imageClasses = []string{
	moderation_model.ImageClassDrawing, moderation_model.ImageClassHentai, moderation_model.ImageClassNeutral,
	moderation_model.ImageClassPorn, moderation_model.ImageClassSexy,
}

var riskyImageClasses = []string{moderation_model.ImageClassPorn, moderation_model.ImageClassHentai, moderation_model.ImageClassSexy}

// ScanImage stores the nsfwjs analysis that the admin webapp made of the image of an unofficial event (US #307). A
// moderator does not store the analysis of an event they created (R14).
func (s *ModerationService) ScanImage(ctx context.Context, admin admin_model.Admin, id int, scan moderation_model.ImageScan) (moderation_model.UnofficialEvent, error) {
	if id <= 0 {
		return moderation_model.UnofficialEvent{}, ErrInvalidEventID
	}
	image := strings.TrimSpace(scan.Image)
	if image == "" {
		return moderation_model.UnofficialEvent{}, fmt.Errorf("%w: the analysed image is required", ErrInvalidScan)
	}
	result, err := ClassifyImage(scan.Predictions)
	if err != nil {
		return moderation_model.UnofficialEvent{}, err
	}
	err = s.repository.SetImageModeration(ctx, id, admin.ID, image, result, func(target moderation_model.ReviewTarget) error {
		return checkNotOwnEvent(admin, target)
	})
	if err != nil {
		return moderation_model.UnofficialEvent{}, mapRepositoryError(err)
	}
	return s.getEvent(ctx, id)
}

// ClassifyImage turns the nsfwjs predictions into an alert: the risky class with the highest probability, and a warning
// when it reaches ImageWarningThreshold. Without any risky class the label is the most probable class and the score 0.
func ClassifyImage(predictions []moderation_model.ImagePrediction) (moderation_model.ImageModeration, error) {
	if len(predictions) == 0 {
		return moderation_model.ImageModeration{}, fmt.Errorf("%w: predictions are required", ErrInvalidScan)
	}
	seen := make(map[string]bool, len(predictions))
	var result moderation_model.ImageModeration
	var top moderation_model.ImagePrediction
	for _, prediction := range predictions {
		class, ok := parseImageClass(prediction.ClassName)
		if !ok {
			return moderation_model.ImageModeration{}, fmt.Errorf("%w: unknown class %q, use %s", ErrInvalidScan, prediction.ClassName, strings.Join(imageClasses, ", "))
		}
		if seen[class] {
			return moderation_model.ImageModeration{}, fmt.Errorf("%w: class %s is repeated", ErrInvalidScan, class)
		}
		seen[class] = true
		if prediction.Probability < 0 || prediction.Probability > 1 {
			return moderation_model.ImageModeration{}, fmt.Errorf("%w: probability of %s must be between 0 and 1", ErrInvalidScan, class)
		}
		if prediction.Probability > top.Probability || top.ClassName == "" {
			top = moderation_model.ImagePrediction{ClassName: class, Probability: prediction.Probability}
		}
		if isRiskyClass(class) && (prediction.Probability > result.Score || result.Label == "") {
			result.Label, result.Score = class, prediction.Probability
		}
	}
	if result.Label == "" {
		result.Label = top.ClassName
	}
	result.Warning = isRiskyClass(result.Label) && result.Score >= ImageWarningThreshold
	return result, nil
}

func parseImageClass(value string) (string, bool) {
	for _, class := range imageClasses {
		if strings.EqualFold(strings.TrimSpace(value), class) {
			return class, true
		}
	}
	return "", false
}

func isRiskyClass(class string) bool {
	return slices.Contains(riskyImageClasses, class)
}

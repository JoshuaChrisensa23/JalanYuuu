package ingestor

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadCuratedJSON reads the verified Indonesian tourism places dataset from disk.
func LoadCuratedJSON(filePath string) ([]PlaceInput, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read curated dataset %s: %w", filePath, err)
	}

	var places []PlaceInput
	if err := json.Unmarshal(raw, &places); err != nil {
		return nil, fmt.Errorf("parse curated dataset %s: %w", filePath, err)
	}

	for i := range places {
		if places[i].Source == "" {
			places[i].Source = "curated_web"
		}
	}
	return places, nil
}

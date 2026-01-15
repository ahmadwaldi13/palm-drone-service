package estate

import (
	"encoding/json"
	"net/http"
	"sort"
)

func Stats(w http.ResponseWriter, r *http.Request, estateID string) {
	EstateVault.RLock()
	estate, ok := EstateVault.data[estateID]
	EstateVault.RUnlock()

	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if len(estate.Trees) == 0 {
		json.NewEncoder(w).Encode(map[string]int{
			"count":  0,
			"max":    0,
			"min":    0,
			"median": 0,
		})
		return
	}

	heights := make([]int, 0, len(estate.Trees))
	for _, h := range estate.Trees {
		heights = append(heights, h)
	}

	sort.Ints(heights)

	count := len(heights)
	min := heights[0]
	max := heights[count-1]

	median := 0
	if count%2 == 1 {
		median = heights[count/2]
	} else {
		median = (heights[count/2-1] + heights[count/2]) / 2
	}

	json.NewEncoder(w).Encode(map[string]int{
		"count":  count,
		"min":    min,
		"max":    max,
		"median": median,
	})
}

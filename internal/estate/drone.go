package estate

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
)

func DronePlan(w http.ResponseWriter, r *http.Request, estateID string) {
	EstateVault.RLock()
	estate, ok := EstateVault.data[estateID]
	EstateVault.RUnlock()

	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	maxDistance := math.MaxInt64
	if q := r.URL.Query().Get("max_distance"); q != "" {
		var parsed int
		if _, err := fmt.Sscan(q, &parsed); err != nil || parsed <= 0 {
			http.Error(w, "invalid max_distance", http.StatusBadRequest)
			return
		}
		maxDistance = parsed
	}

	total := 0
	currZ := 0
	restX, restY := 1, 1

	for y := 1; y <= estate.Length; y++ {
		leftToRight := y%2 == 1

		for step := 1; step <= estate.Width; step++ {
			x := step
			if !leftToRight {
				x = estate.Width - step + 1
			}

			key := fmt.Sprintf("%d:%d", x, y)
			treeHeight := estate.Trees[key]
			targetZ := 1
			if treeHeight > 0 {
				targetZ = treeHeight + 1
			}

			vertical := abs(currZ - targetZ)
			if total+vertical > maxDistance {
				respondRest(w, maxDistance, restX, restY)
				return
			}

			total += vertical
			currZ = targetZ
			restX, restY = x, y

			if !(x == 1 && y == 1) {
				if total+10 > maxDistance {
					respondRest(w, maxDistance, restX, restY)
					return
				}
				total += 10
			}
		}
	}

	if total+currZ > maxDistance {
		respondRest(w, maxDistance, restX, restY)
		return
	}
	total += currZ

	json.NewEncoder(w).Encode(map[string]int{
		"distance": total,
	})
}

func respondRest(w http.ResponseWriter, dist, x, y int) {
	json.NewEncoder(w).Encode(map[string]any{
		"distance": dist,
		"rest": map[string]int{
			"x": x,
			"y": y,
		},
	})
}


func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

# Estate Drone Monitoring API

This project implements a simple backend service to manage palm oil estates and
simulate drone monitoring paths based on predefined traversal rules.

## How to Run

```bash
go mod tidy
go run ./cmd/server
Server will start on port 8080.

API Endpoints
POST /estate
Create a new estate with given width and length.

POST /estate/{id}/tree
Add a tree to a specific plot inside an estate.

GET /estate/{id}/stats
Return tree statistics including count, min, max, and median height.

GET /estate/{id}/drone-plan
Calculate total drone travel distance following a zig-zag traversal pattern.

GET /estate/{id}/drone-plan?max_distance=N
(Optional) Stop the drone once the maximum allowed travel distance is reached and
return the first landing position.

Drone Traversal Logic
The drone traverses the estate row by row in a zig-zag pattern.
For each plot, the drone adjusts its altitude to 1 meter above ground or
1 meter above the tree if present.

Before every movement, the algorithm ensures the total distance does not exceed
the maximum allowed distance. If it would exceed, the drone stops at the previous
position and reports it as the resting point.

Time complexity: O(width × length)

```

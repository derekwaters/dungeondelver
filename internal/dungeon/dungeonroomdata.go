package dungeon

import (
	"math"
	"slices"
	"github.com/gopxl/pixel/v2"
//	"github.com/derekwaters/pixelframework"
)


const ROOM_WIDTH		= 8
const ROOM_HEIGHT		= 8

type DungeonRoomData struct {
	
}

func (room DungeonRoomData) AStarReconstructPath(cameFrom map[pixel.Vec]pixel.Vec, current pixel.Vec) []pixel.Vec {
	totalPath := make([]pixel.Vec, 0)
	found := true
	for ; found; current, found = cameFrom[current] {
		totalPath = append(totalPath, current)
	}
	return totalPath
}

func (room DungeonRoomData) AStarGetNeighbours(currentNode pixel.Vec) []pixel.Vec {
	res := make([]pixel.Vec, 0)
	if currentNode.Y > 0 /* && notAWall(currentNode.X, currentNode.Y - 1) */ {
		res = append(res, pixel.V(currentNode.X, currentNode.Y - 1))
	}
	if currentNode.X > 0 /* && notAWall(currentNode.X - 1, currentNode.Y) */ {
		res = append(res, pixel.V(currentNode.X - 1, currentNode.Y))
	}
	if currentNode.Y < ROOM_HEIGHT - 1 /* && notAWall(currentNode.X, currentNode.Y + 1) */ {
		res = append(res, pixel.V(currentNode.X, currentNode.Y + 1))
	}
	if currentNode.X < ROOM_WIDTH - 1 /* && notAWall(currentNode.X + 1, currentNode.Y) */ {
		res = append(res, pixel.V(currentNode.X + 1, currentNode.Y))
	}
	return res
}

func (room DungeonRoomData) AStarHeuristic(from pixel.Vec, to pixel.Vec) int {
	return int(math.Abs(from.X - to.X) + math.Abs(from.Y - to.Y))
}

func (room DungeonRoomData) AStarLowestFScore(searchSet []pixel.Vec, fScores map[pixel.Vec]int) pixel.Vec {
	lowestIdx := 0
	lowestFScore := fScores[searchSet[lowestIdx]]
	for idx := 1; idx < len(searchSet); idx++ {
		if fScores[searchSet[idx]] < lowestFScore {
			lowestIdx = idx
			lowestFScore = fScores[searchSet[lowestIdx]]
		}
	}
	return searchSet[lowestIdx]
}


func (room DungeonRoomData) AStarShortestPath(from pixel.Vec, to pixel.Vec) []pixel.Vec {
	
	// Let's do an A*

	// The set of nodes we've already discovered -> this should be a priority queue
	openSet := make([]pixel.Vec, 0)
	openSet = append(openSet, from)

	cameFrom := make(map[pixel.Vec]pixel.Vec)
	
	gScore := make(map[pixel.Vec]int)
	gScore[from] = 0

	fScore := make(map[pixel.Vec]int)
	fScore[from] = room.AStarHeuristic(from, to)

	for ; len(openSet) > 0;  {

		currentNode := room.AStarLowestFScore(openSet, fScore)
		if currentNode == to {
			// We found it
			return room.AStarReconstructPath(cameFrom, currentNode)
		}

		currentNodeIndex := slices.Index(openSet, currentNode)
		openSet = append(openSet[:currentNodeIndex], openSet[currentNodeIndex + 1:]...)
		neighbours := room.AStarGetNeighbours(currentNode)
		// For non-weighted travel times use this
		tentativeGScore := gScore[currentNode] + 1
		for neighbourIndex := 0; neighbourIndex < len(neighbours); neighbourIndex++ {
			neighbour := neighbours[neighbourIndex]

			// For weighted travel times implement this
			// tentativeGScore = gScore[currentNode] + distanceWeight(currentNode, neighbour)
			if tentativeGScore < gScore[neighbour] {
				// This path to neighbour is better than any previous one. Record it!
				cameFrom[neighbour] = currentNode
				gScore[neighbour] = tentativeGScore
				fScore[neighbour] = tentativeGScore + room.AStarHeuristic(neighbour, to)
				if slices.Index(openSet, neighbour) < 0 {
					openSet = append(openSet, neighbour)
				}
			}
		}
	}
	// Didn't find a path
	return nil
}

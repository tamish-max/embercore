package plan

import "fmt"

// TopoSort returns steps grouped into layers using Kahn's algorithm.
// Steps within the same layer have no mutual dependencies and can run
// in parallel. Returns an error if the graph contains cycles.
func TopoSort(steps []Step) ([][]Step, error) {
	if len(steps) == 0 {
		return nil, nil
	}

	stepByID := make(map[string]Step, len(steps))
	inDegree := make(map[string]int, len(steps))
	dependents := make(map[string][]string, len(steps))

	for _, s := range steps {
		stepByID[s.ID] = s
		inDegree[s.ID] = len(s.DependsOn)
		for _, dep := range s.DependsOn {
			dependents[dep] = append(dependents[dep], s.ID)
		}
	}

	// Seed queue with steps that have no dependencies.
	var queue []string
	for _, s := range steps {
		if inDegree[s.ID] == 0 {
			queue = append(queue, s.ID)
		}
	}

	var layers [][]Step
	processed := 0

	for len(queue) > 0 {
		layer := make([]Step, 0, len(queue))
		var nextQueue []string
		for _, id := range queue {
			layer = append(layer, stepByID[id])
			processed++
			for _, dep := range dependents[id] {
				inDegree[dep]--
				if inDegree[dep] == 0 {
					nextQueue = append(nextQueue, dep)
				}
			}
		}
		layers = append(layers, layer)
		queue = nextQueue
	}

	if processed != len(steps) {
		return nil, fmt.Errorf("plan: circular dependency (cycle detected in step dependencies)")
	}

	return layers, nil
}

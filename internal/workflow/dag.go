package workflow

import (
	"fmt"
)

type DAG struct {
	tasks map[string]*Task
}

func NewDAG(tasks map[string]*Task) *DAG {
	return &DAG{
		tasks: tasks,
	}
}

func (d *DAG) TopologicalSort() ([][]string, error) {
	inDegree := make(map[string]int)
	for taskID := range d.tasks {
		inDegree[taskID] = 0
	}

	for taskID, task := range d.tasks {
		for range task.DependsOn {
			inDegree[taskID]++
		}
	}

	var layers [][]string
	currentLayer := []string{}
	for taskID, degree := range inDegree {
		if degree == 0 {
			currentLayer = append(currentLayer, taskID)
		}
	}

	if len(currentLayer) == 0 {
		return nil, fmt.Errorf("no tasks with zero in-degree found, possible cycle")
	}

	processed := make(map[string]bool)

	for len(currentLayer) > 0 {
		layers = append(layers, currentLayer)

		for _, taskID := range currentLayer {
			processed[taskID] = true
		}

		nextLayer := []string{}
		for taskID, task := range d.tasks {
			if processed[taskID] {
				continue
			}

			allDepsProcessed := true
			for _, depID := range task.DependsOn {
				if !processed[depID] {
					allDepsProcessed = false
					break
				}
			}

			if allDepsProcessed {
				nextLayer = append(nextLayer, taskID)
			}
		}

		currentLayer = nextLayer
	}

	if len(processed) != len(d.tasks) {
		return nil, fmt.Errorf("not all tasks processed, workflow contains cycle or unreachable tasks")
	}

	return layers, nil
}

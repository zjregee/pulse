import { useCallback, useMemo } from 'react';
import ReactFlow, {
  Node,
  Edge,
  Background,
  BackgroundVariant,
  useNodesState,
  useEdgesState,
  NodeMouseHandler,
} from 'reactflow';
import 'reactflow/dist/style.css';
import { Workflow, Task } from '@/types/workflow';
import TaskNode from './TaskNode';

interface WorkflowDAGProps {
  workflow: Workflow;
  onNodeClick?: (task: Task) => void;
  selectedTaskId?: string | null;
}

const nodeTypes = {
  taskNode: TaskNode,
};

// Calculate positions using a simple DAG layout algorithm
function calculateNodePositions(workflow: Workflow, selectedTaskId?: string | null) {
  const nodes: Node[] = [];
  const edges: Edge[] = [];

  // Build dependency graph
  const taskMap = new Map(workflow.tasks.map(t => [t.id, t]));
  const levels: string[][] = [];
  const visited = new Set<string>();

  // Find tasks with no dependencies (level 0)
  const rootTasks = workflow.tasks.filter(t => t.dependsOn.length === 0);
  levels.push(rootTasks.map(t => t.id));
  rootTasks.forEach(t => visited.add(t.id));

  // Build subsequent levels
  let currentLevel = 0;
  while (visited.size < workflow.tasks.length && currentLevel < 20) {
    const nextLevel: string[] = [];

    workflow.tasks.forEach(task => {
      if (visited.has(task.id)) return;

      // Check if all dependencies are satisfied
      const allDepsSatisfied = task.dependsOn.every(dep => visited.has(dep));
      if (allDepsSatisfied) {
        nextLevel.push(task.id);
        visited.add(task.id);
      }
    });

    if (nextLevel.length > 0) {
      levels.push(nextLevel);
    }
    currentLevel++;
  }

  // Create nodes with calculated positions
  const xSpacing = 300;
  const ySpacing = 150;

  levels.forEach((level, levelIndex) => {
    level.forEach((taskId, indexInLevel) => {
      const task = taskMap.get(taskId)!;
      const xOffset = (level.length - 1) * xSpacing / 2;

      nodes.push({
        id: taskId,
        type: 'taskNode',
        position: {
          x: indexInLevel * xSpacing - xOffset + 400,
          y: levelIndex * ySpacing + 50,
        },
        data: { task, isSelected: taskId === selectedTaskId },
      });
    });
  });

  // Create edges
  workflow.tasks.forEach(task => {
    task.dependsOn.forEach(depId => {
      edges.push({
        id: `${depId}-${task.id}`,
        source: depId,
        target: task.id,
        animated: task.status === 'running',
        style: {
          stroke: task.status === 'failed' ? '#ef4444' :
                  task.status === 'completed' ? '#22c55e' :
                  task.status === 'running' ? '#eab308' : '#6b7280',
          strokeWidth: 2,
        },
      });
    });
  });

  return { nodes, edges };
}

export function WorkflowDAG({ workflow, onNodeClick, selectedTaskId }: WorkflowDAGProps) {
  const { nodes: initialNodes, edges: initialEdges } = useMemo(
    () => calculateNodePositions(workflow, selectedTaskId),
    [workflow, selectedTaskId]
  );

  const [nodes, setNodes, onNodesChange] = useNodesState(initialNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(initialEdges);

  const handleNodeClick: NodeMouseHandler = useCallback(
    (event, node) => {
      if (onNodeClick) {
        const task = workflow.tasks.find((t) => t.id === node.id);
        if (task) {
          onNodeClick(task);
        }
      }
    },
    [workflow.tasks, onNodeClick]
  );

  return (
    <div className="h-full border rounded-lg bg-card [&_.react-flow\_\_attribution]:hidden">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onNodeClick={handleNodeClick}
        nodeTypes={nodeTypes}
        fitView
        minZoom={0.1}
        maxZoom={2}
      >
        <Background variant={BackgroundVariant.Dots} gap={12} size={1} />
      </ReactFlow>
    </div>
  );
}

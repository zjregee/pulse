import { memo } from 'react';
import { Handle, Position } from 'reactflow';
import { Task, TaskStatus } from '@/types/workflow';
import { CheckCircle2, XCircle, Clock, Circle, Loader2 } from 'lucide-react';

interface TaskNodeData {
  task: Task;
  isSelected?: boolean;
}

const getStatusColor = (status?: TaskStatus) => {
  switch (status) {
    case 'completed':
      return 'bg-green-500/20 border-green-500';
    case 'running':
      return 'bg-yellow-500/20 border-yellow-500';
    case 'failed':
      return 'bg-red-500/20 border-red-500';
    case 'pending':
      return 'bg-blue-500/20 border-blue-500';
    default:
      return 'bg-muted border-muted-foreground';
  }
};

const getStatusIcon = (status?: TaskStatus) => {
  switch (status) {
    case 'completed':
      return <CheckCircle2 className="h-4 w-4 text-green-500" />;
    case 'running':
      return <Loader2 className="h-4 w-4 text-yellow-500 animate-spin" />;
    case 'failed':
      return <XCircle className="h-4 w-4 text-red-500" />;
    case 'pending':
      return <Clock className="h-4 w-4 text-blue-500" />;
    default:
      return <Circle className="h-4 w-4 text-muted-foreground" />;
  }
};

function TaskNode({ data }: { data: TaskNodeData }) {
  const { task, isSelected } = data;

  return (
    <div
      className={`px-4 py-3 rounded-lg border-2 min-w-[200px] transition-all cursor-pointer ${getStatusColor(task.status)} ${
        isSelected ? 'ring-4 ring-primary ring-offset-2 shadow-lg scale-105' : 'hover:shadow-md'
      }`}
    >
      <Handle type="target" position={Position.Top} className="!bg-primary" />

      <div className="flex items-start gap-2">
        {getStatusIcon(task.status)}
        <div className="flex-1">
          <div className="font-semibold text-sm">{task.name || task.id}</div>
          {task.description && (
            <div className="text-xs text-muted-foreground mt-1 line-clamp-2">
              {task.description}
            </div>
          )}
          <div className="flex items-center gap-2 mt-2 text-xs">
            <span className="px-2 py-0.5 bg-background/50 rounded">
              {task.agentType}
            </span>
            {task.loopCount > 1 && (
              <span className="px-2 py-0.5 bg-background/50 rounded">
                ×{task.loopCount}
              </span>
            )}
          </div>
        </div>
      </div>

      <Handle type="source" position={Position.Bottom} className="!bg-primary" />
    </div>
  );
}

export default memo(TaskNode);

import { Workflow } from '@/types/workflow';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Play,
  MoreVertical,
  Clock,
  CheckCircle2,
  XCircle,
  Circle,
  Eye,
  Trash2,
  Edit,
} from 'lucide-react';
import { formatDistanceToNow } from 'date-fns';
import { Link } from 'react-router-dom';

interface WorkflowCardProps {
  workflow: Workflow;
  onExecute?: (id: string) => void;
  onDelete?: (id: string) => void;
}

const getStatusIcon = (status?: string) => {
  switch (status) {
    case 'completed':
      return <CheckCircle2 className="h-4 w-4" />;
    case 'running':
      return <Clock className="h-4 w-4 animate-pulse" />;
    case 'failed':
      return <XCircle className="h-4 w-4" />;
    default:
      return <Circle className="h-4 w-4" />;
  }
};

const getStatusBadgeVariant = (status?: string) => {
  switch (status) {
    case 'completed':
      return 'success';
    case 'running':
      return 'warning';
    case 'failed':
      return 'destructive';
    default:
      return 'secondary';
  }
};

export function WorkflowCard({ workflow, onExecute, onDelete }: WorkflowCardProps) {
  return (
    <Card className="hover:shadow-lg transition-shadow">
      <CardHeader>
        <div className="flex items-start justify-between">
          <div className="flex-1">
            <div className="flex items-center gap-2 mb-2">
              <CardTitle className="text-base">{workflow.name}</CardTitle>
              <Badge variant={getStatusBadgeVariant(workflow.status)}>
                <span className="flex items-center gap-1">
                  {getStatusIcon(workflow.status)}
                  {workflow.status || 'idle'}
                </span>
              </Badge>
            </div>
            <CardDescription className="text-sm">{workflow.description}</CardDescription>
          </div>
          <Button variant="ghost" size="icon">
            <MoreVertical className="h-4 w-4" />
          </Button>
        </div>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          {/* Stats */}
          <div className="grid grid-cols-3 gap-4 text-sm">
            <div>
              <p className="text-muted-foreground text-xs">Tasks</p>
              <p className="text-lg font-semibold">{workflow.tasks.length}</p>
            </div>
            <div>
              <p className="text-muted-foreground text-xs">Total Runs</p>
              <p className="text-lg font-semibold">{workflow.totalRuns || 0}</p>
            </div>
            <div>
              <p className="text-muted-foreground text-xs">Success Rate</p>
              <p className="text-lg font-semibold">
                {workflow.successRate ? `${workflow.successRate}%` : 'N/A'}
              </p>
            </div>
          </div>

          {/* Last run info */}
          {workflow.lastRunAt && (
            <div className="text-sm text-muted-foreground">
              Last run {formatDistanceToNow(workflow.lastRunAt, { addSuffix: true })}
            </div>
          )}

          {/* Actions */}
          <div className="flex gap-2 pt-2">
            <Link to={`/workflows/${workflow.id}`} className="flex-1">
              <Button variant="outline" className="w-full">
                <Eye className="h-4 w-4 mr-2" />
                View Details
              </Button>
            </Link>
            <Button
              variant="default"
              onClick={() => onExecute?.(workflow.id)}
              disabled={workflow.status === 'running'}
            >
              <Play className="h-4 w-4 mr-2" />
              Execute
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onClick={() => onDelete?.(workflow.id)}
            >
              <Trash2 className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

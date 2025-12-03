import { useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { mockWorkflows, mockWorkflowRuns } from '@/lib/mock-data';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import {
  ArrowLeft,
  CheckCircle2,
  XCircle,
  Loader2,
  Clock,
  Calendar,
  User,
  Zap,
  ChevronDown,
  ChevronUp,
} from 'lucide-react';
import { format } from 'date-fns';

export function WorkflowRunDetail() {
  const { id, runId } = useParams<{ id: string; runId: string }>();
  const workflow = mockWorkflows.find((w) => w.id === id);
  const run = mockWorkflowRuns.find((r) => r.id === runId);
  const [expandedTasks, setExpandedTasks] = useState<Set<string>>(new Set());

  const toggleTaskExpansion = (taskId: string) => {
    setExpandedTasks((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(taskId)) {
        newSet.delete(taskId);
      } else {
        newSet.add(taskId);
      }
      return newSet;
    });
  };

  if (!workflow || !run) {
    return (
      <div className="space-y-6">
        <div className="flex items-center gap-4">
          <Link to="/workflows">
            <Button variant="outline" size="icon">
              <ArrowLeft className="h-4 w-4" />
            </Button>
          </Link>
          <h1 className="text-3xl font-bold">Run Not Found</h1>
        </div>
        <p className="text-muted-foreground">
          The workflow run you're looking for doesn't exist.
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Link to={`/workflows/${id}`}>
            <Button variant="outline" size="icon">
              <ArrowLeft className="h-4 w-4" />
            </Button>
          </Link>
          <div>
            <div className="flex items-center gap-2 mb-1">
              <h1 className="text-3xl font-bold">{workflow.name}</h1>
              <Badge
                variant={
                  run.status === 'completed'
                    ? 'success'
                    : run.status === 'failed'
                    ? 'destructive'
                    : run.status === 'running'
                    ? 'warning'
                    : 'secondary'
                }
              >
                <span className="flex items-center gap-1">
                  {run.status === 'completed' && (
                    <CheckCircle2 className="h-3 w-3" />
                  )}
                  {run.status === 'failed' && <XCircle className="h-3 w-3" />}
                  {run.status === 'running' && (
                    <Loader2 className="h-3 w-3 animate-spin" />
                  )}
                  {run.status}
                </span>
              </Badge>
            </div>
            <p className="text-muted-foreground">Run ID: {run.id}</p>
          </div>
        </div>
      </div>

      {/* Run Overview */}
      <div className="grid gap-4 md:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Started At</CardTitle>
            <Calendar className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-sm font-bold">
              {format(run.startedAt, 'MMM dd, HH:mm:ss')}
            </div>
          </CardContent>
        </Card>

        {run.completedAt && (
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
              <CardTitle className="text-sm font-medium">Completed At</CardTitle>
              <Calendar className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent className="py-2">
              <div className="text-sm font-bold">
                {format(run.completedAt, 'MMM dd, HH:mm:ss')}
              </div>
            </CardContent>
          </Card>
        )}

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Duration</CardTitle>
            <Clock className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-sm font-bold">
              {run.duration || 'Running...'}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Triggered By</CardTitle>
            {run.triggeredBy === 'manual' && (
              <User className="h-4 w-4 text-muted-foreground" />
            )}
            {run.triggeredBy === 'schedule' && (
              <Clock className="h-4 w-4 text-muted-foreground" />
            )}
            {run.triggeredBy === 'api' && (
              <Zap className="h-4 w-4 text-muted-foreground" />
            )}
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-sm font-bold capitalize">
              {run.triggeredBy}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Error Message */}
      {run.error && (
        <Card className="border-destructive">
          <CardHeader className="py-3">
            <CardTitle className="text-base text-destructive flex items-center gap-2">
              <XCircle className="h-5 w-5" />
              Error
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-sm">{run.error}</p>
          </CardContent>
        </Card>
      )}

      {/* Task Executions */}
      <Card>
        <CardHeader className="py-3">
          <CardTitle className="text-base">Task Executions</CardTitle>
          <CardDescription className="text-sm">
            Detailed execution information for each task
          </CardDescription>
        </CardHeader>
        <CardContent>
          {!run.tasks || run.tasks.length === 0 ? (
            <div className="text-center py-8 text-muted-foreground">
              No task execution details available
            </div>
          ) : (
            <div className="space-y-3">
              {run.tasks.map((task) => (
                <div
                  key={task.taskId}
                  className="border rounded-lg overflow-hidden"
                >
                  {/* Task Header */}
                  <div
                    className="p-4 hover:bg-accent/50 transition-colors cursor-pointer"
                    onClick={() => toggleTaskExpansion(task.taskId)}
                  >
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <Badge
                          variant={
                            task.status === 'completed'
                              ? 'success'
                              : task.status === 'failed'
                              ? 'destructive'
                              : task.status === 'running'
                              ? 'warning'
                              : 'secondary'
                          }
                        >
                          <span className="flex items-center gap-1">
                            {task.status === 'completed' && (
                              <CheckCircle2 className="h-3 w-3" />
                            )}
                            {task.status === 'failed' && (
                              <XCircle className="h-3 w-3" />
                            )}
                            {task.status === 'running' && (
                              <Loader2 className="h-3 w-3 animate-spin" />
                            )}
                            {task.status}
                          </span>
                        </Badge>
                        <span className="font-medium">{task.taskName}</span>
                      </div>
                      <div className="flex items-center gap-4">
                        {task.duration && (
                          <span className="text-sm text-muted-foreground">
                            {task.duration}
                          </span>
                        )}
                        {expandedTasks.has(task.taskId) ? (
                          <ChevronUp className="h-4 w-4" />
                        ) : (
                          <ChevronDown className="h-4 w-4" />
                        )}
                      </div>
                    </div>

                    {/* Timing Info */}
                    <div className="flex items-center gap-4 mt-2 text-xs text-muted-foreground">
                      <span>
                        Started: {format(task.startedAt, 'HH:mm:ss')}
                      </span>
                      {task.completedAt && (
                        <span>
                          Completed: {format(task.completedAt, 'HH:mm:ss')}
                        </span>
                      )}
                    </div>
                  </div>

                  {/* Expanded Task Details */}
                  {expandedTasks.has(task.taskId) && (
                    <div className="border-t bg-muted/30">
                      <div className="p-4 space-y-4">
                        {/* Input */}
                        {task.input && (
                          <div>
                            <h4 className="text-sm font-medium mb-2">Input</h4>
                            <pre className="text-xs bg-background border rounded p-3 overflow-x-auto">
                              {JSON.stringify(task.input, null, 2)}
                            </pre>
                          </div>
                        )}

                        {/* Output */}
                        {task.output && (
                          <div>
                            <h4 className="text-sm font-medium mb-2">Output</h4>
                            <pre className="text-xs bg-background border rounded p-3 overflow-x-auto">
                              {JSON.stringify(task.output, null, 2)}
                            </pre>
                          </div>
                        )}

                        {/* Logs */}
                        {task.logs && (
                          <div>
                            <h4 className="text-sm font-medium mb-2">Logs</h4>
                            <pre className="text-xs bg-background border rounded p-3 overflow-x-auto whitespace-pre-wrap">
                              {task.logs}
                            </pre>
                          </div>
                        )}

                        {/* Error */}
                        {task.error && (
                          <div>
                            <h4 className="text-sm font-medium mb-2 text-destructive">
                              Error
                            </h4>
                            <pre className="text-xs bg-destructive/10 border border-destructive/20 rounded p-3 overflow-x-auto">
                              {task.error}
                            </pre>
                          </div>
                        )}

                        {/* Artifacts */}
                        {task.artifacts && task.artifacts.length > 0 && (
                          <div>
                            <h4 className="text-sm font-medium mb-2">
                              Artifacts
                            </h4>
                            <ul className="text-xs space-y-1">
                              {task.artifacts.map((artifact, idx) => (
                                <li
                                  key={idx}
                                  className="text-muted-foreground"
                                >
                                  {artifact}
                                </li>
                              ))}
                            </ul>
                          </div>
                        )}
                      </div>
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

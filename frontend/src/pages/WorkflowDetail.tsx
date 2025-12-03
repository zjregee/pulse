import { useState, useCallback, useMemo } from 'react';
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
import { WorkflowDAG } from '@/components/workflow/WorkflowDAG';
import { TaskConfigDrawer } from '@/components/workflow/TaskConfigDrawer';
import { Task } from '@/types/workflow';
import {
  ArrowLeft,
  Play,
  Edit,
  Trash2,
  Clock,
  Calendar,
  CheckCircle2,
  Activity,
  Power,
  XCircle,
  Loader2,
  User,
  Zap,
  ChevronLeft,
  ChevronRight,
} from 'lucide-react';
import { format, formatDistanceToNow } from 'date-fns';

export function WorkflowDetail() {
  const { id } = useParams<{ id: string }>();
  const workflow = mockWorkflows.find((w) => w.id === id);
  const [selectedTask, setSelectedTask] = useState<Task | null>(null);
  const [isDrawerOpen, setIsDrawerOpen] = useState(false);
  const [isEnabled, setIsEnabled] = useState(workflow?.enabled ?? true);
  const [currentPage, setCurrentPage] = useState(1);
  const itemsPerPage = 10;

  // Get workflow runs for this workflow with pagination
  const allWorkflowRuns = useMemo(
    () => mockWorkflowRuns.filter((run) => run.workflowId === id),
    [id]
  );

  const totalPages = Math.ceil(allWorkflowRuns.length / itemsPerPage);
  const workflowRuns = useMemo(
    () => {
      const startIndex = (currentPage - 1) * itemsPerPage;
      return allWorkflowRuns.slice(startIndex, startIndex + itemsPerPage);
    },
    [allWorkflowRuns, currentPage]
  );

  const handleNodeClick = useCallback((task: Task) => {
    setSelectedTask(task);
    setIsDrawerOpen(true);
  }, []);

  const handleCloseDrawer = useCallback(() => {
    setIsDrawerOpen(false);
    setTimeout(() => setSelectedTask(null), 300); // Wait for animation
  }, []);

  const handleSaveTask = useCallback((updatedTask: Task) => {
    // TODO: Implement save functionality
    console.log('Saving task:', updatedTask);
    // For now, just update the mock data
    if (workflow) {
      const taskIndex = workflow.tasks.findIndex((t) => t.id === updatedTask.id);
      if (taskIndex !== -1) {
        workflow.tasks[taskIndex] = updatedTask;
      }
    }
  }, [workflow]);

  const handleToggleEnabled = useCallback(() => {
    setIsEnabled(!isEnabled);
    // TODO: Implement API call to update workflow enabled status
    console.log('Toggling workflow enabled:', !isEnabled);
  }, [isEnabled]);

  if (!workflow) {
    return (
      <div className="space-y-6">
        <div className="flex items-center gap-4">
          <Link to="/workflows">
            <Button variant="outline" size="icon">
              <ArrowLeft className="h-4 w-4" />
            </Button>
          </Link>
          <h1 className="text-3xl font-bold">Workflow Not Found</h1>
        </div>
        <p className="text-muted-foreground">
          The workflow you're looking for doesn't exist.
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Link to="/workflows">
            <Button variant="outline" size="icon">
              <ArrowLeft className="h-4 w-4" />
            </Button>
          </Link>
          <div>
            <div className="flex items-center gap-2 mb-1">
              <h1 className="text-3xl font-bold">{workflow.name}</h1>
              <Badge variant={workflow.status === 'completed' ? 'success' : 'secondary'}>
                {workflow.status || 'idle'}
              </Badge>
            </div>
            <p className="text-muted-foreground">{workflow.description}</p>
          </div>
        </div>
        <div className="flex gap-2">
          <Link to={`/workflows/${id}/settings`}>
            <Button variant="outline">
              <Edit className="h-4 w-4 mr-2" />
              Settings
            </Button>
          </Link>
          <Button variant="outline">
            <Trash2 className="h-4 w-4 mr-2" />
            Delete
          </Button>
          <Button
            variant={isEnabled ? 'default' : 'outline'}
            onClick={handleToggleEnabled}
          >
            <Power className="h-4 w-4 mr-2" />
            {isEnabled ? 'Enabled' : 'Disabled'}
          </Button>
          <Button disabled={workflow.status === 'running' || !isEnabled}>
            <Play className="h-4 w-4 mr-2" />
            Execute Once
          </Button>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid gap-4 md:grid-cols-5">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Total Runs</CardTitle>
            <Play className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-2xl font-bold">{workflow.totalRuns || 0}</div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Success Rate</CardTitle>
            <CheckCircle2 className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-2xl font-bold">
              {workflow.successRate ? `${workflow.successRate}%` : 'N/A'}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Avg Duration</CardTitle>
            <Clock className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-lg font-bold">
              {workflow.averageDuration || '2m 34s'}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Last Run</CardTitle>
            <Calendar className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-sm font-medium">
              {workflow.lastRunAt
                ? format(workflow.lastRunAt, 'MMM dd, HH:mm')
                : 'Never'}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2 py-3">
            <CardTitle className="text-sm font-medium">Last Updated</CardTitle>
            <Activity className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent className="py-2">
            <div className="text-sm font-medium">
              {format(workflow.updatedAt, 'MMM dd, HH:mm')}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* DAG Visualization with Side Panel */}
      <div className="flex gap-0 items-stretch h-[600px]">
        <Card className="flex-1 flex flex-col">
          <CardHeader className="py-3">
            <CardTitle className="text-base">Task Flow</CardTitle>
            <CardDescription className="text-sm">
              Visual representation of task dependencies and execution flow
            </CardDescription>
          </CardHeader>
          <CardContent className="flex-1 py-3">
            <WorkflowDAG
              workflow={workflow}
              onNodeClick={handleNodeClick}
              selectedTaskId={selectedTask?.id}
            />
          </CardContent>
        </Card>

        {/* Task Configuration Drawer */}
        <TaskConfigDrawer
          task={selectedTask}
          isOpen={isDrawerOpen}
          onClose={handleCloseDrawer}
          onSave={handleSaveTask}
        />
      </div>

      {/* Execution History */}
      <Card>
        <CardHeader className="py-3">
          <CardTitle className="text-base">Execution History</CardTitle>
          <CardDescription className="text-sm">
            Recent workflow execution history and results
          </CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          {workflowRuns.length === 0 ? (
            <div className="text-center py-8 text-muted-foreground">
              No execution history yet
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead className="border-b bg-muted/50">
                  <tr>
                    <th className="text-left text-xs font-medium text-muted-foreground p-3">
                      Status
                    </th>
                    <th className="text-left text-xs font-medium text-muted-foreground p-3">
                      Started At
                    </th>
                    <th className="text-left text-xs font-medium text-muted-foreground p-3">
                      Completed At
                    </th>
                    <th className="text-left text-xs font-medium text-muted-foreground p-3">
                      Duration
                    </th>
                    <th className="text-left text-xs font-medium text-muted-foreground p-3">
                      Triggered By
                    </th>
                    <th className="text-left text-xs font-medium text-muted-foreground p-3">
                      Error
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {workflowRuns.map((run) => (
                    <tr
                      key={run.id}
                      className="border-b hover:bg-accent/50 transition-colors"
                    >
                      <td className="p-3">
                        <Link
                          to={`/workflows/${id}/runs/${run.id}`}
                          className="flex items-center gap-2"
                        >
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
                              {run.status === 'failed' && (
                                <XCircle className="h-3 w-3" />
                              )}
                              {run.status === 'running' && (
                                <Loader2 className="h-3 w-3 animate-spin" />
                              )}
                              {run.status}
                            </span>
                          </Badge>
                        </Link>
                      </td>
                      <td className="p-3">
                        <Link
                          to={`/workflows/${id}/runs/${run.id}`}
                          className="text-sm"
                        >
                          {format(run.startedAt, 'MMM dd, HH:mm:ss')}
                        </Link>
                      </td>
                      <td className="p-3">
                        <Link
                          to={`/workflows/${id}/runs/${run.id}`}
                          className="text-sm"
                        >
                          {run.completedAt
                            ? format(run.completedAt, 'MMM dd, HH:mm:ss')
                            : '-'}
                        </Link>
                      </td>
                      <td className="p-3">
                        <Link
                          to={`/workflows/${id}/runs/${run.id}`}
                          className="text-sm"
                        >
                          {run.duration || 'Running...'}
                        </Link>
                      </td>
                      <td className="p-3">
                        <Link
                          to={`/workflows/${id}/runs/${run.id}`}
                          className="flex items-center gap-1 text-sm"
                        >
                          {run.triggeredBy === 'manual' && (
                            <User className="h-3 w-3" />
                          )}
                          {run.triggeredBy === 'schedule' && (
                            <Clock className="h-3 w-3" />
                          )}
                          {run.triggeredBy === 'api' && (
                            <Zap className="h-3 w-3" />
                          )}
                          <span className="capitalize">{run.triggeredBy}</span>
                        </Link>
                      </td>
                      <td className="p-3">
                        <Link
                          to={`/workflows/${id}/runs/${run.id}`}
                          className="text-sm"
                        >
                          {run.error ? (
                            <span className="text-destructive">{run.error}</span>
                          ) : (
                            '-'
                          )}
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {workflowRuns.length > 0 && totalPages > 1 && (
            <div className="flex items-center justify-between border-t px-4 py-3">
              <div className="text-sm text-muted-foreground">
                Showing {(currentPage - 1) * itemsPerPage + 1} to{' '}
                {Math.min(currentPage * itemsPerPage, allWorkflowRuns.length)} of{' '}
                {allWorkflowRuns.length} runs
              </div>
              <div className="flex items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setCurrentPage((p) => Math.max(1, p - 1))}
                  disabled={currentPage === 1}
                >
                  <ChevronLeft className="h-4 w-4" />
                  Previous
                </Button>
                <div className="flex items-center gap-1">
                  {Array.from({ length: totalPages }, (_, i) => i + 1).map((page) => {
                    // Show first page, last page, current page, and pages around current
                    const showPage =
                      page === 1 ||
                      page === totalPages ||
                      (page >= currentPage - 1 && page <= currentPage + 1);

                    const showEllipsis =
                      (page === currentPage - 2 && currentPage > 3) ||
                      (page === currentPage + 2 && currentPage < totalPages - 2);

                    if (showEllipsis) {
                      return (
                        <span key={page} className="px-2 text-muted-foreground">
                          ...
                        </span>
                      );
                    }

                    if (!showPage) return null;

                    return (
                      <Button
                        key={page}
                        variant={currentPage === page ? 'default' : 'outline'}
                        size="sm"
                        onClick={() => setCurrentPage(page)}
                        className="min-w-[2.5rem]"
                      >
                        {page}
                      </Button>
                    );
                  })}
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setCurrentPage((p) => Math.min(totalPages, p + 1))}
                  disabled={currentPage === totalPages}
                >
                  Next
                  <ChevronRight className="h-4 w-4" />
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

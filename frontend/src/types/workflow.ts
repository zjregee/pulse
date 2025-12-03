export type AgentType = 'claude_code' | 'claude-code';

export type TaskStatus = 'pending' | 'running' | 'completed' | 'failed' | 'skipped';

export interface Task {
  id: string;
  name?: string;
  description?: string;
  agentType: AgentType;
  prompt: string;
  promptPath?: string;
  workDir?: string;
  env?: string[];
  dependsOn: string[];
  loopCount: number;
  metadata?: Record<string, any>;
  status?: TaskStatus;
}

export interface Workflow {
  id: string;
  name: string;
  description: string;
  enabled?: boolean; // Whether the workflow is enabled
  tasks: Task[];
  createdAt: Date;
  updatedAt: Date;
  lastRunAt?: Date;
  status?: 'idle' | 'running' | 'completed' | 'failed';
  totalRuns?: number;
  successRate?: number;
  averageDuration?: string;
  scheduleEnabled?: boolean;
  scheduleExpression?: string; // cron expression
  timezone?: string;
  retryPolicy?: {
    maxRetries: number;
    retryDelay: number; // in seconds
  };
  notifications?: {
    enabled: boolean;
    onSuccess: boolean;
    onFailure: boolean;
    emails?: string[];
  };
}

export interface WorkflowConfig {
  name: string;
  description: string;
  defaults?: {
    env?: string[];
  };
  tasks: Omit<Task, 'status'>[];
}

export interface WorkflowStats {
  totalTasks: number;
  averageDuration?: string;
  lastSuccess?: Date;
  lastFailure?: Date;
}

export interface TaskExecution {
  taskId: string;
  taskName: string;
  status: 'completed' | 'failed' | 'running' | 'skipped';
  startedAt: Date;
  completedAt?: Date;
  duration?: string;
  input?: Record<string, any>;
  output?: Record<string, any>;
  logs?: string;
  error?: string;
  artifacts?: string[];
}

export interface WorkflowRun {
  id: string;
  workflowId: string;
  status: 'running' | 'completed' | 'failed' | 'cancelled';
  startedAt: Date;
  completedAt?: Date;
  duration?: string;
  triggeredBy: 'manual' | 'schedule' | 'api';
  error?: string;
  tasks?: TaskExecution[];
}

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  CheckCircle2,
  XCircle,
  Clock,
  Activity,
  TrendingUp,
  PlayCircle,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import {
  LineChart,
  Line,
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts';
import { format } from 'date-fns';

// Mock data
const stats = [
  {
    title: 'Total Workflows',
    value: '12',
    change: '+2 this week',
    icon: Activity,
    color: 'text-blue-500',
  },
  {
    title: 'Active Schedules',
    value: '8',
    change: '3 running now',
    icon: Clock,
    color: 'text-yellow-500',
  },
  {
    title: 'Success Rate',
    value: '94.2%',
    change: '+2.1% from last week',
    icon: TrendingUp,
    color: 'text-green-500',
  },
  {
    title: 'Total Runs Today',
    value: '127',
    change: '23 in progress',
    icon: PlayCircle,
    color: 'text-purple-500',
  },
];

const executionData = [
  { time: '00:00', success: 12, failed: 1 },
  { time: '04:00', success: 18, failed: 2 },
  { time: '08:00', success: 35, failed: 3 },
  { time: '12:00', success: 42, failed: 1 },
  { time: '16:00', success: 38, failed: 2 },
  { time: '20:00', success: 28, failed: 1 },
];

const recentRuns = [
  {
    id: '1',
    workflow: 'Data Pipeline Daily',
    status: 'success',
    duration: '2m 34s',
    time: new Date(Date.now() - 1000 * 60 * 15),
  },
  {
    id: '2',
    workflow: 'Model Training',
    status: 'running',
    duration: '15m 22s',
    time: new Date(Date.now() - 1000 * 60 * 45),
  },
  {
    id: '3',
    workflow: 'API Health Check',
    status: 'success',
    duration: '12s',
    time: new Date(Date.now() - 1000 * 60 * 120),
  },
  {
    id: '4',
    workflow: 'Database Backup',
    status: 'failed',
    duration: '5m 11s',
    time: new Date(Date.now() - 1000 * 60 * 180),
  },
  {
    id: '5',
    workflow: 'Log Analysis',
    status: 'success',
    duration: '3m 45s',
    time: new Date(Date.now() - 1000 * 60 * 240),
  },
];

const getStatusIcon = (status: string) => {
  switch (status) {
    case 'success':
      return <CheckCircle2 className="h-4 w-4 text-green-500" />;
    case 'failed':
      return <XCircle className="h-4 w-4 text-red-500" />;
    case 'running':
      return <Clock className="h-4 w-4 text-yellow-500 animate-pulse" />;
    default:
      return null;
  }
};

const getStatusBadge = (status: string) => {
  const baseClass = 'px-2 py-1 rounded-full text-xs font-medium';
  switch (status) {
    case 'success':
      return `${baseClass} bg-green-500/10 text-green-500`;
    case 'failed':
      return `${baseClass} bg-red-500/10 text-red-500`;
    case 'running':
      return `${baseClass} bg-yellow-500/10 text-yellow-500`;
    default:
      return baseClass;
  }
};

export function Dashboard() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-muted-foreground">
          Overview of your workflow executions and system health
        </p>
      </div>

      {/* Stats Grid */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        {stats.map((stat) => {
          const Icon = stat.icon;
          return (
            <Card key={stat.title}>
              <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-sm font-medium">
                  {stat.title}
                </CardTitle>
                <Icon className={`h-4 w-4 ${stat.color}`} />
              </CardHeader>
              <CardContent>
                <div className="text-2xl font-bold">{stat.value}</div>
                <p className="text-xs text-muted-foreground">{stat.change}</p>
              </CardContent>
            </Card>
          );
        })}
      </div>

      {/* Charts */}
      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Execution Trends</CardTitle>
            <CardDescription>Success vs Failed runs over time</CardDescription>
          </CardHeader>
          <CardContent>
            <ResponsiveContainer width="100%" height={300}>
              <AreaChart data={executionData}>
                <CartesianGrid strokeDasharray="3 3" className="stroke-muted" />
                <XAxis dataKey="time" className="text-xs" />
                <YAxis className="text-xs" />
                <Tooltip
                  contentStyle={{
                    backgroundColor: 'hsl(var(--card))',
                    border: '1px solid hsl(var(--border))',
                    borderRadius: '0.5rem',
                  }}
                />
                <Area
                  type="monotone"
                  dataKey="success"
                  stackId="1"
                  stroke="rgb(34, 197, 94)"
                  fill="rgb(34, 197, 94)"
                  fillOpacity={0.6}
                />
                <Area
                  type="monotone"
                  dataKey="failed"
                  stackId="1"
                  stroke="rgb(239, 68, 68)"
                  fill="rgb(239, 68, 68)"
                  fillOpacity={0.6}
                />
              </AreaChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Success Rate</CardTitle>
            <CardDescription>Daily success rate percentage</CardDescription>
          </CardHeader>
          <CardContent>
            <ResponsiveContainer width="100%" height={300}>
              <LineChart
                data={executionData.map((d) => ({
                  time: d.time,
                  rate: ((d.success / (d.success + d.failed)) * 100).toFixed(1),
                }))}
              >
                <CartesianGrid strokeDasharray="3 3" className="stroke-muted" />
                <XAxis dataKey="time" className="text-xs" />
                <YAxis className="text-xs" domain={[0, 100]} />
                <Tooltip
                  contentStyle={{
                    backgroundColor: 'hsl(var(--card))',
                    border: '1px solid hsl(var(--border))',
                    borderRadius: '0.5rem',
                  }}
                />
                <Line
                  type="monotone"
                  dataKey="rate"
                  stroke="rgb(59, 130, 246)"
                  strokeWidth={2}
                  dot={{ fill: 'rgb(59, 130, 246)', r: 4 }}
                />
              </LineChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      </div>

      {/* Recent Runs */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle>Recent Runs</CardTitle>
              <CardDescription>Latest workflow executions</CardDescription>
            </div>
            <Button variant="outline" size="sm">
              View All
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {recentRuns.map((run) => (
              <div
                key={run.id}
                className="flex items-center justify-between p-4 border rounded-lg hover:bg-accent/50 transition-colors"
              >
                <div className="flex items-center gap-4">
                  {getStatusIcon(run.status)}
                  <div>
                    <p className="font-medium">{run.workflow}</p>
                    <p className="text-sm text-muted-foreground">
                      {format(run.time, 'MMM dd, HH:mm')} • {run.duration}
                    </p>
                  </div>
                </div>
                <div className="flex items-center gap-3">
                  <span className={getStatusBadge(run.status)}>
                    {run.status}
                  </span>
                  <Button variant="ghost" size="sm">
                    Details
                  </Button>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

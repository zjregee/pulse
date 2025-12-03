import { useState, useCallback } from 'react';
import { useParams, Link, useNavigate } from 'react-router-dom';
import { mockWorkflows } from '@/lib/mock-data';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { ArrowLeft, Save, X } from 'lucide-react';

export function WorkflowSettings() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const workflow = mockWorkflows.find((w) => w.id === id);

  const [formData, setFormData] = useState({
    name: workflow?.name || '',
    description: workflow?.description || '',
    scheduleEnabled: workflow?.scheduleEnabled || false,
    scheduleExpression: workflow?.scheduleExpression || '0 0 * * *',
    timezone: workflow?.timezone || 'UTC',
    maxRetries: workflow?.retryPolicy?.maxRetries || 0,
    retryDelay: workflow?.retryPolicy?.retryDelay || 60,
    notificationsEnabled: workflow?.notifications?.enabled || false,
    onSuccess: workflow?.notifications?.onSuccess || false,
    onFailure: workflow?.notifications?.onFailure || true,
    emails: workflow?.notifications?.emails?.join(', ') || '',
  });

  const handleSave = useCallback(() => {
    console.log('Saving workflow settings:', formData);
    // TODO: Implement API call to save settings
    navigate(`/workflows/${id}`);
  }, [formData, id, navigate]);

  const handleCancel = useCallback(() => {
    navigate(`/workflows/${id}`);
  }, [id, navigate]);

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
            <h1 className="text-3xl font-bold">Workflow Settings</h1>
            <p className="text-muted-foreground mt-1">{workflow.name}</p>
          </div>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" onClick={handleCancel}>
            <X className="h-4 w-4 mr-2" />
            Cancel
          </Button>
          <Button onClick={handleSave}>
            <Save className="h-4 w-4 mr-2" />
            Save Changes
          </Button>
        </div>
      </div>

      {/* Basic Information */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Basic Information</CardTitle>
          <CardDescription className="text-sm">
            Update workflow name and description
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <label className="text-sm font-medium mb-2 block">
              Workflow Name
            </label>
            <Input
              value={formData.name}
              onChange={(e) =>
                setFormData({ ...formData, name: e.target.value })
              }
              placeholder="Enter workflow name"
            />
          </div>
          <div>
            <label className="text-sm font-medium mb-2 block">
              Description
            </label>
            <textarea
              className="w-full min-h-[100px] px-3 py-2 text-sm rounded-md border border-input bg-background"
              value={formData.description}
              onChange={(e) =>
                setFormData({ ...formData, description: e.target.value })
              }
              placeholder="Enter workflow description"
            />
          </div>
        </CardContent>
      </Card>

      {/* Schedule Configuration */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Schedule Configuration</CardTitle>
          <CardDescription className="text-sm">
            Configure automated workflow execution schedule
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center gap-2">
            <input
              type="checkbox"
              id="scheduleEnabled"
              checked={formData.scheduleEnabled}
              onChange={(e) =>
                setFormData({ ...formData, scheduleEnabled: e.target.checked })
              }
              className="w-4 h-4 rounded border-input"
            />
            <label htmlFor="scheduleEnabled" className="text-sm font-medium">
              Enable Scheduled Execution
            </label>
          </div>

          {formData.scheduleEnabled && (
            <>
              <div>
                <label className="text-sm font-medium mb-2 block">
                  Cron Expression
                </label>
                <Input
                  value={formData.scheduleExpression}
                  onChange={(e) =>
                    setFormData({
                      ...formData,
                      scheduleExpression: e.target.value,
                    })
                  }
                  placeholder="0 0 * * *"
                />
                <p className="text-xs text-muted-foreground mt-1">
                  Examples: "0 0 * * *" (daily at midnight), "0 */6 * * *"
                  (every 6 hours)
                </p>
              </div>
              <div>
                <label className="text-sm font-medium mb-2 block">
                  Timezone
                </label>
                <select
                  className="w-full px-3 py-2 text-sm rounded-md border border-input bg-background"
                  value={formData.timezone}
                  onChange={(e) =>
                    setFormData({ ...formData, timezone: e.target.value })
                  }
                >
                  <option value="UTC">UTC</option>
                  <option value="America/New_York">America/New_York</option>
                  <option value="America/Los_Angeles">
                    America/Los_Angeles
                  </option>
                  <option value="Europe/London">Europe/London</option>
                  <option value="Asia/Shanghai">Asia/Shanghai</option>
                  <option value="Asia/Tokyo">Asia/Tokyo</option>
                </select>
              </div>
            </>
          )}
        </CardContent>
      </Card>

      {/* Retry Policy */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Retry Policy</CardTitle>
          <CardDescription className="text-sm">
            Configure automatic retry behavior on failure
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <label className="text-sm font-medium mb-2 block">
              Max Retries
            </label>
            <Input
              type="number"
              min="0"
              max="10"
              value={formData.maxRetries}
              onChange={(e) =>
                setFormData({
                  ...formData,
                  maxRetries: parseInt(e.target.value) || 0,
                })
              }
            />
            <p className="text-xs text-muted-foreground mt-1">
              Number of times to retry on failure (0 = no retry)
            </p>
          </div>
          <div>
            <label className="text-sm font-medium mb-2 block">
              Retry Delay (seconds)
            </label>
            <Input
              type="number"
              min="0"
              value={formData.retryDelay}
              onChange={(e) =>
                setFormData({
                  ...formData,
                  retryDelay: parseInt(e.target.value) || 0,
                })
              }
            />
            <p className="text-xs text-muted-foreground mt-1">
              Delay between retry attempts
            </p>
          </div>
        </CardContent>
      </Card>

      {/* Notifications */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Notifications</CardTitle>
          <CardDescription className="text-sm">
            Configure email notifications for workflow events
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center gap-2">
            <input
              type="checkbox"
              id="notificationsEnabled"
              checked={formData.notificationsEnabled}
              onChange={(e) =>
                setFormData({
                  ...formData,
                  notificationsEnabled: e.target.checked,
                })
              }
              className="w-4 h-4 rounded border-input"
            />
            <label
              htmlFor="notificationsEnabled"
              className="text-sm font-medium"
            >
              Enable Notifications
            </label>
          </div>

          {formData.notificationsEnabled && (
            <>
              <div className="space-y-2">
                <div className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    id="onSuccess"
                    checked={formData.onSuccess}
                    onChange={(e) =>
                      setFormData({ ...formData, onSuccess: e.target.checked })
                    }
                    className="w-4 h-4 rounded border-input"
                  />
                  <label htmlFor="onSuccess" className="text-sm">
                    Notify on Success
                  </label>
                </div>
                <div className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    id="onFailure"
                    checked={formData.onFailure}
                    onChange={(e) =>
                      setFormData({ ...formData, onFailure: e.target.checked })
                    }
                    className="w-4 h-4 rounded border-input"
                  />
                  <label htmlFor="onFailure" className="text-sm">
                    Notify on Failure
                  </label>
                </div>
              </div>
              <div>
                <label className="text-sm font-medium mb-2 block">
                  Email Recipients
                </label>
                <Input
                  value={formData.emails}
                  onChange={(e) =>
                    setFormData({ ...formData, emails: e.target.value })
                  }
                  placeholder="email1@example.com, email2@example.com"
                />
                <p className="text-xs text-muted-foreground mt-1">
                  Comma-separated email addresses
                </p>
              </div>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

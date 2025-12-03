import { useState, useEffect, useCallback } from 'react';
import { Task } from '@/types/workflow';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { X, Save, Trash2, Plus } from 'lucide-react';

interface TaskConfigDrawerProps {
  task: Task | null;
  isOpen: boolean;
  onClose: () => void;
  onSave: (task: Task) => void;
}

export function TaskConfigDrawer({
  task,
  isOpen,
  onClose,
  onSave,
}: TaskConfigDrawerProps) {
  const [editedTask, setEditedTask] = useState<Task | null>(null);
  const [newEnvVar, setNewEnvVar] = useState('');
  const [newDependency, setNewDependency] = useState('');

  useEffect(() => {
    if (task) {
      setEditedTask({ ...task });
    }
  }, [task]);

  // Handle ESC key to close drawer
  useEffect(() => {
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && isOpen) {
        onClose();
      }
    };

    if (isOpen) {
      document.addEventListener('keydown', handleEscape);
    }

    return () => {
      document.removeEventListener('keydown', handleEscape);
    };
  }, [isOpen, onClose]);

  const handleSave = () => {
    if (editedTask) {
      onSave(editedTask);
      onClose();
    }
  };

  const handleAddEnv = () => {
    if (newEnvVar.trim() && editedTask) {
      setEditedTask({
        ...editedTask,
        env: [...(editedTask.env || []), newEnvVar.trim()],
      });
      setNewEnvVar('');
    }
  };

  const handleRemoveEnv = (index: number) => {
    if (editedTask) {
      const newEnv = [...(editedTask.env || [])];
      newEnv.splice(index, 1);
      setEditedTask({ ...editedTask, env: newEnv });
    }
  };

  const handleAddDependency = () => {
    if (newDependency.trim() && editedTask && !editedTask.dependsOn.includes(newDependency.trim())) {
      setEditedTask({
        ...editedTask,
        dependsOn: [...editedTask.dependsOn, newDependency.trim()],
      });
      setNewDependency('');
    }
  };

  const handleRemoveDependency = (dep: string) => {
    if (editedTask) {
      setEditedTask({
        ...editedTask,
        dependsOn: editedTask.dependsOn.filter((d) => d !== dep),
      });
    }
  };

  // Don't render if never opened
  if (!editedTask && !isOpen) return null;

  return (
    <div
      className={`h-full bg-background border shadow-lg flex-shrink-0 transition-all duration-300 rounded-lg flex flex-col ${
        isOpen ? 'w-[420px] ml-4' : 'w-0 ml-0 overflow-hidden border-0'
      }`}
    >
        {isOpen && editedTask && (
          <>
        {/* Header */}
        <div className="sticky top-0 bg-background border-b px-4 py-3 flex items-center justify-between">
          <div>
            <h2 className="text-base font-semibold">Task Configuration</h2>
            <p className="text-xs text-muted-foreground mt-0.5">
              {editedTask.id}
            </p>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose}>
            <X className="h-4 w-4" />
          </Button>
        </div>

        {/* Content */}
        <div className="p-4 space-y-3 overflow-y-auto flex-1">
          {/* Basic Info */}
          <div className="space-y-3">
            <div>
              <label className="text-sm font-medium mb-1.5 block">
                Task Name
              </label>
              <Input
                value={editedTask.name || ''}
                onChange={(e) =>
                  setEditedTask({ ...editedTask, name: e.target.value })
                }
                placeholder="Enter task name"
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-1.5 block">
                Description
              </label>
              <textarea
                className="w-full min-h-[60px] px-3 py-2 text-sm rounded-md border border-input bg-background"
                value={editedTask.description || ''}
                onChange={(e) =>
                  setEditedTask({ ...editedTask, description: e.target.value })
                }
                placeholder="Enter task description"
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-1.5 block">
                Agent Type
              </label>
              <select
                className="w-full px-3 py-2 text-sm rounded-md border border-input bg-background"
                value={editedTask.agentType}
                onChange={(e) =>
                  setEditedTask({
                    ...editedTask,
                    agentType: e.target.value as Task['agentType'],
                  })
                }
              >
                <option value="claude_code">claude_code</option>
                <option value="claude-code">claude-code</option>
              </select>
            </div>

            <div>
              <label className="text-sm font-medium mb-1.5 block">Prompt</label>
              <textarea
                className="w-full min-h-[90px] px-3 py-2 text-sm rounded-md border border-input bg-background font-mono"
                value={editedTask.prompt}
                onChange={(e) =>
                  setEditedTask({ ...editedTask, prompt: e.target.value })
                }
                placeholder="Enter task prompt"
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-1.5 block">
                Work Directory
              </label>
              <Input
                value={editedTask.workDir || ''}
                onChange={(e) =>
                  setEditedTask({ ...editedTask, workDir: e.target.value })
                }
                placeholder="/path/to/working/directory"
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-1.5 block">
                Loop Count
              </label>
              <Input
                type="number"
                min="1"
                value={editedTask.loopCount}
                onChange={(e) =>
                  setEditedTask({
                    ...editedTask,
                    loopCount: parseInt(e.target.value) || 1,
                  })
                }
              />
            </div>
          </div>

          {/* Dependencies */}
          <div>
            <label className="text-sm font-medium mb-1.5 block">
              Dependencies
            </label>
            <div className="flex gap-2 mb-3 flex-wrap">
              {editedTask.dependsOn.map((dep) => (
                <Badge
                  key={dep}
                  variant="secondary"
                  className="pl-3 pr-1 py-1"
                >
                  {dep}
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-4 w-4 ml-1 hover:bg-destructive/20"
                    onClick={() => handleRemoveDependency(dep)}
                  >
                    <X className="h-3 w-3" />
                  </Button>
                </Badge>
              ))}
            </div>
            <div className="flex gap-2">
              <Input
                value={newDependency}
                onChange={(e) => setNewDependency(e.target.value)}
                placeholder="Add dependency (task ID)"
                onKeyPress={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    handleAddDependency();
                  }
                }}
              />
              <Button
                variant="outline"
                size="icon"
                onClick={handleAddDependency}
              >
                <Plus className="h-4 w-4" />
              </Button>
            </div>
          </div>

          {/* Environment Variables */}
          <div>
            <label className="text-sm font-medium mb-1.5 block">
              Environment Variables
            </label>
            <div className="space-y-2 mb-3">
              {editedTask.env?.map((env, idx) => (
                <div
                  key={idx}
                  className="flex items-center gap-2 p-2 bg-muted rounded"
                >
                  <code className="flex-1 text-xs">{env}</code>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-6 w-6"
                    onClick={() => handleRemoveEnv(idx)}
                  >
                    <Trash2 className="h-3 w-3" />
                  </Button>
                </div>
              ))}
            </div>
            <div className="flex gap-2">
              <Input
                value={newEnvVar}
                onChange={(e) => setNewEnvVar(e.target.value)}
                placeholder="KEY=value"
                onKeyPress={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    handleAddEnv();
                  }
                }}
              />
              <Button variant="outline" size="icon" onClick={handleAddEnv}>
                <Plus className="h-4 w-4" />
              </Button>
            </div>
          </div>
        </div>

        {/* Footer */}
        <div className="sticky bottom-0 bg-background border-t px-4 py-3 flex gap-2">
          <Button variant="outline" onClick={onClose} className="flex-1">
            Cancel
          </Button>
          <Button onClick={handleSave} className="flex-1">
            <Save className="h-4 w-4 mr-2" />
            Save Changes
          </Button>
        </div>
        </>
        )}
    </div>
  );
}

import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { WorkflowCard } from '@/components/workflow/WorkflowCard';
import { mockWorkflows } from '@/lib/mock-data';
import { Plus, Search } from 'lucide-react';

export function Workflows() {
  const [searchQuery, setSearchQuery] = useState('');
  const [workflows] = useState(mockWorkflows);

  const filteredWorkflows = workflows.filter(
    (wf) =>
      wf.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      wf.description.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const handleExecute = (id: string) => {
    console.log('Execute workflow:', id);
    // TODO: Implement API call
    alert(`Executing workflow ${id}`);
  };

  const handleDelete = (id: string) => {
    console.log('Delete workflow:', id);
    // TODO: Implement API call with confirmation
    if (confirm('Are you sure you want to delete this workflow?')) {
      alert(`Deleting workflow ${id}`);
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Workflows</h1>
          <p className="text-muted-foreground mt-2">
            Manage and execute your workflow definitions
          </p>
        </div>
        <Button>
          <Plus className="h-4 w-4 mr-2" />
          Create Workflow
        </Button>
      </div>

      {/* Search and Filters */}
      <div className="flex items-center gap-4">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Search workflows..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-10"
          />
        </div>
      </div>

      {/* Stats Summary */}
      <div className="grid grid-cols-4 gap-4">
        <div className="p-3 border rounded-lg">
          <p className="text-xs text-muted-foreground">Total Workflows</p>
          <p className="text-2xl font-bold mt-1">{workflows.length}</p>
        </div>
        <div className="p-3 border rounded-lg">
          <p className="text-xs text-muted-foreground">Running</p>
          <p className="text-2xl font-bold text-yellow-500 mt-1">
            {workflows.filter((w) => w.status === 'running').length}
          </p>
        </div>
        <div className="p-3 border rounded-lg">
          <p className="text-xs text-muted-foreground">Completed</p>
          <p className="text-2xl font-bold text-green-500 mt-1">
            {workflows.filter((w) => w.status === 'completed').length}
          </p>
        </div>
        <div className="p-3 border rounded-lg">
          <p className="text-xs text-muted-foreground">Failed</p>
          <p className="text-2xl font-bold text-red-500 mt-1">
            {workflows.filter((w) => w.status === 'failed').length}
          </p>
        </div>
      </div>

      {/* Workflow Grid */}
      {filteredWorkflows.length === 0 ? (
        <div className="text-center py-12 border rounded-lg">
          <p className="text-muted-foreground">No workflows found</p>
        </div>
      ) : (
        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-2 xl:grid-cols-3">
          {filteredWorkflows.map((workflow) => (
            <WorkflowCard
              key={workflow.id}
              workflow={workflow}
              onExecute={handleExecute}
              onDelete={handleDelete}
            />
          ))}
        </div>
      )}
    </div>
  );
}

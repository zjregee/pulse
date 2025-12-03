import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { Layout } from './components/layout/Layout';
import { Dashboard } from './pages/Dashboard';
import { Workflows } from './pages/Workflows';
import { WorkflowDetail } from './pages/WorkflowDetail';
import { WorkflowSettings } from './pages/WorkflowSettings';
import { WorkflowRunDetail } from './pages/WorkflowRunDetail';
import { Schedules } from './pages/Schedules';
import { Runs } from './pages/Runs';
import { Metrics } from './pages/Metrics';

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<Dashboard />} />
          <Route path="workflows" element={<Workflows />} />
          <Route path="workflows/:id" element={<WorkflowDetail />} />
          <Route path="workflows/:id/settings" element={<WorkflowSettings />} />
          <Route path="workflows/:id/runs/:runId" element={<WorkflowRunDetail />} />
          <Route path="schedules" element={<Schedules />} />
          <Route path="runs" element={<Runs />} />
          <Route path="metrics" element={<Metrics />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;

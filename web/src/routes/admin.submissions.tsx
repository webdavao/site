import { createFileRoute } from '@tanstack/react-router';
import { SubmissionsTab } from '@/components/admin/AdminTabs';
import { useAdminWorkspace } from '@/components/admin/AdminWorkspaceContext';

export const Route = createFileRoute('/admin/submissions')({
  head: () => ({
    meta: [
      { title: 'Submissions · webDavao Admin' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
  }),
  component: AdminSubmissionsPage,
});

function AdminSubmissionsPage() {
  const { issues, loadIssues } = useAdminWorkspace();
  const navigate = Route.useNavigate();

  return (
    <SubmissionsTab
      issues={issues}
      onOpenIssue={(id) => {
        void navigate({ to: '/admin/newsletter', search: { issue: id } });
      }}
      onPromoted={() => {
        void loadIssues();
      }}
    />
  );
}

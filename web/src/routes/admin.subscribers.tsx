import { createFileRoute } from '@tanstack/react-router';
import { SyncHealthTab } from '@/components/admin/AdminTabs';
import { useAdminWorkspace } from '@/components/admin/AdminWorkspaceContext';

export const Route = createFileRoute('/admin/subscribers')({
  head: () => ({
    meta: [
      { title: 'Subscribers · webDavao Admin' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
  }),
  component: AdminSubscribersPage,
});

function AdminSubscribersPage() {
  const { auth, setSyncBadge } = useAdminWorkspace();

  return (
    <SyncHealthTab
      onUpdated={setSyncBadge}
      resendConfigured={auth.resendConfigured}
      audienceConfigured={auth.audienceConfigured}
    />
  );
}

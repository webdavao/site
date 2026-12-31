import { createFileRoute } from '@tanstack/react-router';
import { SettingsTab } from '@/components/admin/AdminTabs';

export const Route = createFileRoute('/admin/settings')({
  head: () => ({
    meta: [
      { title: 'Settings · webDavao Admin' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
  }),
  component: AdminSettingsPage,
});

function AdminSettingsPage() {
  return <SettingsTab />;
}

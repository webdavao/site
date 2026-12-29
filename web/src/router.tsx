import { QueryClient } from '@tanstack/react-query';
import { createRouter } from '@tanstack/react-router';
import { setupRouterSsrQueryIntegration } from '@tanstack/react-router-ssr-query';
import type { TemplateAssets } from '@nedpals/pbssr/react';
import { routeTree } from './routeTree.gen';
import type { RouterRuntime } from './routes/__root';

interface Bootstrap {
  assets: TemplateAssets;
}

export const emptyAssets = (): TemplateAssets => ({
  scripts: [],
  stylesheets: [],
  modulePreloads: [],
  inlineScripts: [],
  headAssets: [],
  bodyAssets: [],
});

export function createAppRouter(
  options: {
    assets?: TemplateAssets;
    isServer?: boolean;
  } = {},
) {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 60_000,
        gcTime: Infinity,
        retry: false,
      },
    },
  });

  const runtime: RouterRuntime = {
    assets: options.assets ?? emptyAssets(),
  };

  const router = createRouter({
    routeTree,
    trailingSlash: 'preserve',
    isServer: options.isServer,
    context: { queryClient, runtime },
    dehydrate: (): Bootstrap => ({
      assets: runtime.assets,
    }),
    hydrate: (data: Bootstrap) => {
      runtime.assets = data.assets;
    },
  });

  setupRouterSsrQueryIntegration({
    router,
    queryClient,
  });

  return router;
}

declare module '@tanstack/react-router' {
  interface Register {
    router: ReturnType<typeof createAppRouter>;
  }
}

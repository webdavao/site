import { createHtmlResponse, extractTemplateAssets } from '@nedpals/pbssr/server';
import {
  createRequestHandler,
  defaultRenderHandler,
  getSsrStatus,
} from '@tanstack/react-router/ssr/server';
import { RouterContextProvider } from '@tanstack/react-router';
import { renderToString } from 'react-dom/server';
import { createAppRouter } from './router';
import { SiteDocument } from './routes/__root';

export default async function fetch(
  request: Request,
  context: { template: string },
) {
  const assets = extractTemplateAssets(context.template);
  return createRequestHandler({
    request,
    createRouter: () => createAppRouter({ assets, isServer: true }),
  })(
    new URL(request.url).searchParams.has('headOnly')
      ? ({ router, responseHeaders }) =>
          createHtmlResponse(
            renderToString(
              <RouterContextProvider router={router}>
                <SiteDocument assets={assets} />
              </RouterContextProvider>,
            ),
            { status: getSsrStatus(router), headers: responseHeaders },
          )
      : defaultRenderHandler,
  );
}

import { badgeVariants } from '../../../components/ui/badge'

import { createFileRoute, getRouteApi } from '@tanstack/react-router'
import { loadWorkspaceSettings } from '../../../server/workspace-settings'

const rootApi = getRouteApi('__root__')

export const Route = createFileRoute('/workspaces/$workspaceId/')({
  loader: ({ params }) => {
    const workspaceId = Number(params.workspaceId)
    if (!Number.isInteger(workspaceId) || workspaceId <= 0) return Promise.resolve({ status: 'denied' as const })
    return loadWorkspaceSettings({ data: { workspaceId } })
  },
  component: WorkspaceHomePage,
})

function WorkspaceHomePage() {
  const data = Route.useLoaderData()
  const locale = rootApi.useLoaderData()?.shell?.user.locale
  const spanish = locale === 'es'
  if (data.status === 'signed-out') return <p>{spanish ? 'Inicia sesión para ver este espacio de trabajo.' : 'Sign in to view this workspace.'}</p>
  if (data.status === 'denied') return <p role="alert">{spanish ? 'Espacio de trabajo no disponible.' : 'Workspace not available.'}</p>

  const { landing } = data
  const base = `/workspaces/${landing.workspaceId}`
  return (
    <div className="flex flex-col gap-4">
      <h1 data-workspace-home className="text-2xl font-bold">{landing.workspaceName || (spanish ? 'Inicio' : 'Home')}</h1>
      <nav aria-label={spanish ? 'Accesos directos' : 'Shortcuts'}>
        <ul className="flex w-full max-w-xs flex-col gap-1 rounded-sm bg-background p-2 [&_a]:block [&_a]:rounded-sm [&_a]:px-3 [&_a]:py-2 [&_a:hover]:bg-muted [&_a:focus-visible]:outline-2">
          <li><a href={`${base}/settings`}>{spanish ? 'Configuración' : 'Settings'}</a></li>
        </ul>
      </nav>
    </div>
  )
}


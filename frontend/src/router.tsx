import { createBrowserRouter } from 'react-router'
import { AppShell } from './layout/AppShell'
import { AdminOnly, Loading, ManagerOnly, ShellError } from './layout/guards'
import { paths } from './lib/paths'
import { requireSession, sessionRouteId, skipIfLoggedIn } from './lib/session'
import { AcessosPage } from './pages/AcessosPage'
import { ComponentsPage } from './pages/ComponentsPage'
import { EntradaPage } from './pages/EntradaPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PlaceholderPage } from './pages/PlaceholderPage'
import { SenhaPage } from './pages/SenhaPage'

// As rotas só organizam as telas. Quem pode ver o quê é decidido pelo backend
// em cada resposta da API, nunca pelo navegador.
export const router = createBrowserRouter([
  { path: paths.entrada, loader: skipIfLoggedIn, element: <EntradaPage />, hydrateFallbackElement: <Loading /> },
  // Fora da sessão: quem recebe o link ainda não tem como entrar.
  { path: paths.senha, element: <SenhaPage /> },
  {
    id: sessionRouteId,
    loader: requireSession,
    element: <AppShell />,
    errorElement: <ShellError />,
    hydrateFallbackElement: <Loading />,
    children: [
      {
        element: <ManagerOnly />,
        children: [
          { path: paths.painel, element: <PlaceholderPage eyebrow="Visão do RH" title="Painel" /> },
          { path: paths.colaboradores, element: <PlaceholderPage eyebrow="Pessoas" title="Colaboradores" /> },
          { path: `${paths.colaboradores}/:id`, element: <PlaceholderPage eyebrow="Colaborador" title="Perfil" /> },
          { path: paths.novoFeedback, element: <PlaceholderPage eyebrow="Ciclo de feedback" title="Registrar feedback" /> },
          { path: paths.novaPromocao, element: <PlaceholderPage eyebrow="Carreira" title="Promoção" /> },
          { path: paths.organizacao, element: <PlaceholderPage eyebrow="Estrutura" title="Organização" /> },
        ],
      },
      { element: <AdminOnly />, children: [{ path: paths.acessos, element: <AcessosPage /> }] },
      { path: paths.meuEspaco, element: <PlaceholderPage eyebrow="Colaborador" title="Meu espaço" /> },
      { path: paths.componentes, element: <ComponentsPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])

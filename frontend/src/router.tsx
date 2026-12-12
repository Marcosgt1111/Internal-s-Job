import { createBrowserRouter } from 'react-router'
import { AppShell } from './layout/AppShell'
import { paths } from './lib/paths'
import { ComponentsPage } from './pages/ComponentsPage'
import { EntradaPage } from './pages/EntradaPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PlaceholderPage } from './pages/PlaceholderPage'

// As rotas só organizam as telas. Quem pode ver o quê é decidido pelo backend
// em cada resposta da API, nunca pelo navegador.
export const router = createBrowserRouter([
  { path: paths.entrada, element: <EntradaPage /> },
  {
    element: <AppShell />,
    children: [
      { path: paths.painel, element: <PlaceholderPage eyebrow="Visão do RH" title="Painel" /> },
      { path: paths.colaboradores, element: <PlaceholderPage eyebrow="Pessoas" title="Colaboradores" /> },
      { path: paths.perfil(':id'), element: <PlaceholderPage eyebrow="Colaborador" title="Perfil" /> },
      { path: paths.novoFeedback, element: <PlaceholderPage eyebrow="Ciclo de feedback" title="Registrar feedback" /> },
      { path: paths.novaPromocao, element: <PlaceholderPage eyebrow="Carreira" title="Promoção" /> },
      { path: paths.organizacao, element: <PlaceholderPage eyebrow="Estrutura" title="Organização" /> },
      { path: paths.meuEspaco, element: <PlaceholderPage eyebrow="Colaborador" title="Meu espaço" /> },
      { path: paths.componentes, element: <ComponentsPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])

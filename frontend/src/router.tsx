import { createBrowserRouter } from 'react-router'
import { AppShell } from './layout/AppShell'
import { AdminOnly, EmployeeOnly, Loading, ManagerOnly, ShellError } from './layout/guards'
import { paths } from './lib/paths'
import { requireSession, sessionRouteId, skipIfLoggedIn } from './lib/session'
import { AcessosPage } from './pages/AcessosPage'
import { ColaboradorFormPage } from './pages/ColaboradorFormPage'
import { ColaboradoresPage } from './pages/ColaboradoresPage'
import { ComponentsPage } from './pages/ComponentsPage'
import { EntradaPage } from './pages/EntradaPage'
import { EscolherPessoaPage } from './pages/EscolherPessoaPage'
import { FeedbackFormPage } from './pages/FeedbackFormPage'
import { MeuEspacoPage } from './pages/MeuEspacoPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { OrganizacaoPage } from './pages/OrganizacaoPage'
import { PainelPage } from './pages/PainelPage'
import { PerfilPage } from './pages/PerfilPage'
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
          { path: paths.painel, element: <PainelPage /> },
          { path: paths.colaboradores, element: <ColaboradoresPage /> },
          { path: paths.perfil(':id'), element: <PerfilPage /> },
          { path: paths.novoFeedback, element: <EscolherPessoaPage /> },
          { path: paths.feedback(':id'), element: <FeedbackFormPage /> },
          { path: paths.corrigirFeedback(':id', ':reviewId'), element: <FeedbackFormPage /> },
          { path: paths.novaPromocao, element: <PlaceholderPage eyebrow="Carreira" title="Promoção" /> },
          { path: paths.organizacao, element: <OrganizacaoPage /> },
        ],
      },
      {
        element: <AdminOnly />,
        children: [
          { path: paths.novoColaborador, element: <ColaboradorFormPage /> },
          { path: paths.editarColaborador(':id'), element: <ColaboradorFormPage /> },
          { path: paths.acessos, element: <AcessosPage /> },
        ],
      },
      { element: <EmployeeOnly />, children: [{ path: paths.meuEspaco, element: <MeuEspacoPage /> }] },
      { path: paths.componentes, element: <ComponentsPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])

/** Endereços das telas. Um lugar só, para links e rotas não divergirem. */
export const paths = {
  entrada: '/',
  painel: '/painel',
  colaboradores: '/colaboradores',
  perfil: (id: string) => `/colaboradores/${encodeURIComponent(id)}`,
  novoFeedback: '/feedbacks/novo',
  novaPromocao: '/promocoes/nova',
  organizacao: '/organizacao',
  meuEspaco: '/meu-espaco',
  componentes: '/componentes',
} as const

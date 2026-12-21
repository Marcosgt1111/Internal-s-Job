/** Endereços das telas. Um lugar só, para links e rotas não divergirem. */
export const paths = {
  entrada: '/',
  senha: '/senha',
  privacidade: '/privacidade',
  painel: '/painel',
  colaboradores: '/colaboradores',
  novoColaborador: '/colaboradores/novo',
  perfil: (id: number | string) => `/colaboradores/${id}`,
  editarColaborador: (id: number | ':id') => `/colaboradores/${id}/editar`,
  feedback: (id: number | ':id') => `/colaboradores/${id}/feedback`,
  corrigirFeedback: (id: number | ':id', reviewId: number | ':reviewId') =>
    `/colaboradores/${id}/feedback/${reviewId}`,
  promocao: (id: number | string) => `/colaboradores/${id}/promocao`,
  novoFeedback: '/feedbacks/novo',
  organizacao: '/organizacao',
  acessos: '/acessos',
  meuEspaco: '/meu-espaco',
  componentes: '/componentes',
} as const

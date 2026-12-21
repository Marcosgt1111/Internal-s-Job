/**
 * Texto de privacidade (LGPD). Rascunho para aprovação do coordenador e do encarregado da Marking.
 * Mantenha coerente com docs/lgpd/inventario.md: quem vê cada dado e por quanto tempo.
 */
export const privacyVersion = '20/12/2026'

/** Telefone provisório: substituir pelo contato real do encarregado antes do uso pela empresa. */
export const privacyContact = '(00) 0000-0000'

export type PrivacySection = { title: string; items: string[] }

export const privacySections: PrivacySection[] = [
  {
    title: 'Quem cuida dos dados',
    items: [
      'A Marking é a controladora dos dados deste sistema, que serve à gestão de carreira e desempenho das pessoas que trabalham nela.',
      'O sistema roda num computador da própria empresa, na rede interna. Nada é enviado para a internet.',
    ],
  },
  {
    title: 'Quais dados guardamos',
    items: [
      'Conta: e-mail, nome, papel (administrador, líder ou colaborador) e a senha, guardada só de forma cifrada (hash).',
      'Cadastro: nome completo, data de admissão, área de estudo, especialização, time, cargo, nível e remuneração do cargo.',
      'Desempenho: feedbacks com nota e textos, e promoções com data, cargos, remunerações e justificativa.',
      'Segurança: endereço IP e navegador das sessões abertas, tentativas de login e o registro das alterações feitas no sistema (quem fez, o quê e quando, sem copiar salário nem textos pessoais).',
    ],
  },
  {
    title: 'Para que usamos',
    items: [
      'Acompanhar o desempenho, registrar conversas de feedback e decidir promoções, como parte da relação de trabalho.',
      'Proteger o acesso: limitar tentativas de login, encerrar sessões paradas e saber quem alterou cada registro.',
      'Não usamos os dados para outra finalidade, não vendemos e não compartilhamos com terceiros.',
    ],
  },
  {
    title: 'Quem vê o quê',
    items: [
      'Você vê o seu cadastro, o seu salário, os seus feedbacks (depois do prazo de correção de 24 horas) e a sua trajetória em Meu espaço.',
      'O líder vê as pessoas do próprio time, sem salário. A justificativa de uma promoção é lida pela gestão, não pela própria pessoa no sistema.',
      'Administradores veem todos os cadastros, inclusive salários, para fazer a gestão de pessoas.',
    ],
  },
  {
    title: 'Por quanto tempo guardamos',
    items: [
      'Sessões, tentativas de login e links de senha: apagados quando vencem, em até um dia.',
      'Registro das alterações (auditoria): 5 anos, o prazo da legislação trabalhista. Depois é apagado.',
      'Contas desativadas: os dados ficam guardados por até 5 anos após a desativação, pelo mesmo motivo.',
      'Cópias de segurança (backup): guardadas pela administração com o mesmo cuidado dos documentos de RH.',
    ],
  },
  {
    title: 'Seus direitos',
    items: [
      'Você pode pedir para saber quais dados temos sobre você, receber uma cópia deles e corrigir o que estiver errado.',
      'O pedido é feito à administração de RH ou ao encarregado pelo contato abaixo. Respondemos em até 15 dias.',
      'Feedbacks e promoções não são apagados a pedido, porque fazem parte do histórico da relação de trabalho. Se algo estiver errado, a correção fica registrada.',
    ],
  },
]

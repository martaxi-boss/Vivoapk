# Estado de produção — VivoAPK / Jellyfin original

## 4. Estado instalado — confirmado em 01/12/2026 às 17:53 UTC

**A fonte de verdade é a instalação efetiva, o recibo e os hashes, não o histórico de experiências.** A correção focalizada do conector foi instalada pela transação plugin-only existente em [r523](https://github.com/martaxi-boss/VPS/actions/runs/46707508181): REA exit 0, completed=true, production_activation=true, journal_phase=committed, rolled_back=false, quatro serviços ativos. [r524](https://github.com/martaxi-boss/VPS/actions/runs/46708202178) confirmou independentemente DLL carregada, recibo, backend, rollback, HTTPS 200 e higiene. Zero ensaios do player.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0, 2820/2348 ficheiros oficiais preservados |
| Plugin | `e837cc600b8742ed476aa572a33bed141920d45d` |
| SHA256 DLL plugin | `3c434794cb705869c19cda0fc3a1e37ee2a7bcb412cc6c665d39acb33ca40482` |
| Backend | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador | `99097289b480efc084e6ff9d5ef73378895686e5` |
| Compilação/autorização | [46707050118](https://github.com/martaxi-boss/Vivoapk/actions/runs/46707050118), 0 avisos, 0 erros, 25/25 auth/monitor, restantes invariantes aprovadas |
| ZIP do plugin | `77ca51decc97bc34bcc0fed284f078aa922e82f3cab637dea4a5af78b4474bc9` |
| Blob imutável | `8735669b83cb8de5a01a375912fac7bda468a043` |
| Validação adaptador | [46707346085](https://github.com/martaxi-boss/Vivoapk/actions/runs/46707346085), 114 verificações |
| Transação | `8663cd765d402007cf0a542db7cf63de4e60e07f`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `06b858f0cb60fb6da0cd59028870473fbebcfda29e84a60f8323a68afddffcee` |

A correção anterior de múltiplas faixas permanece. Backend, qualidade, Web original, núcleo e configurações preservados. Os PIDs dos outros três serviços não mudaram; o Jellyfin foi reiniciado pela instalação protegida. A transação preservou o snapshot, cópias old/new verificadas e recibo anterior. Não repetir a instalação.

## 5. Correções concluídas e aceitação ainda pendente

- A auditoria [r519](https://github.com/martaxi-boss/VPS/actions/runs/46701411816) confirmou DuckDNS, TLS 1.3, HTTPS, Nginx, sockets e PostgreSQL. [r520](https://github.com/martaxi-boss/VPS/actions/runs/46701801687) teve correlação parcial dos logs; não atribuir os 404/502 partilhados ao último ecrã preto.
- [r521](https://github.com/martaxi-boss/VPS/actions/runs/46706379247) confirmou o backend realmente instalado e a autorização exata de live, VOD e série/episódio. A correção retira a consulta redundante ao catálogo na negociação privada; a pertença e subscrição continuam a ser verificadas pelo backend. As seis rotas do resolver têm prazo total de 45 s, incluindo corpo, com ligação de 5 s; não há retry automático após uma recusa.
- Renovação por prazo real `session_expires_at` antecipado, respeitando o snapshot em RAM; o login nativo não aceita catálogo parcialmente indisponível nem reserva de identidade falhada. O Stop interrompido torna a mesma sessão elegível à recuperação; a negociação seguinte do mesmo dispositivo pode aguardar até 8 s pelo encerramento já iniciado. Os limites de autorização e duas sessões globais/uma por subscritor não foram alterados.
- Diagnóstico privado de etapa/tempo em admissão, probe e negociação, sem revelar nomes, credenciais, URLs privadas ou tokens. [r522](https://github.com/martaxi-boss/VPS/actions/runs/46707122652) confirmou os dez ficheiros alterados, diff --check, escopo de autorização, ausência de alterações ao backend e remoção do checkout temporário. Duas compilações anteriores falharam por escopo de nomes; foram corrigidas antes de qualquer implantação. A rotina de publicação one-shot obsoleta foi substituída, no workflow existente, por publicação do ZIP do build verificado da revisão exata; não cria instalação automática.
- **Próxima validação indispensável:** como houve reinício real, renovar o login na aplicação oficial se o token anterior persistir sem snapshot. Confirmar um canal, mudança de canal/Stop, um filme (incluindo múltiplas faixas) e um episódio com imagem e som; observar a decisão do leitor original, qualidade, arranque e limpeza. Não fazer novos ensaios sintéticos, reinstalações por rotina ou substituir o DNS. Confirmar depois Windows, Android, iOS, LG e Samsung (incluindo disponibilidade da aplicação no equipamento). O conector deve preservar origem e permissões; nenhum contorno de recusas do fornecedor.
- **Limitações restantes:** a reautenticação automática após reinício/expiração de 12 h não está implementada; existe serialização global na admissão/probe; os limites de 2 transmissões e 64 reservas permanentes devem ser dimensionados com as condições do fornecedor e capacidade real antes de comercialização. MonitorEntitlements estava desativado; o backend mantém revalidação de catálogo/media, mas a tarefa periódica de suspensão precisa de validação/ativação segura. As capas nativas e a hierarquia de séries continuam por aceitar. Não inventar cartazes ausentes na origem. r524 contou sete pedidos com campos de credencial em amostra de logs Nginx partilhados sem atribuição ao vhost; ainda não foi alterada a política de logs. Rever a redação de query strings e o escopo dos logs sem expor nem apagar registos partilhados por tentativa.
- O desempenho observado na aplicação, imagem/som e aceitação funcional não estão certificados. Corrigir só falhas concretas dessa observação, sem repetir a auditoria de compatibilidade.

## Higienização física

- A higiene r518 removeu 22/26 árvores desligadas; não recuperar material eliminado. r523/r524: cinco árvores de staging — `e837cc600b8742ed476aa572a33bed141920d45d` (plugin ativo), `7988e572bd520add3129b5110c0b81dce23a1fa2` (backend ativo), `505c6664139723c83835b7487039ec2183fdd054` (fallback imediato/recibo anterior), `1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4` e `68f6496116c3ebcc24b222ea716b14bfdd1efd0a` (dependências de recuperação). Zero pastas de staging órfãs ou temporárias, checkout de revisão e adaptador temporário removidos. Antiga pasta de compilação `jellyfin-auth` ausente. A pasta histórica `source` permanece por referência no serviço base, não é o backend ativo.
- Espaço livre r524: 9.300.480.000 bytes; preservar snapshot e backups, não eliminar rollback para ganhar espaço. Antes de outra implantação, verificar espaço suficiente e reserva. Nome herdado `jellyfin-pink.service` é o Jellyfin original ativo; não remover. Não apagar dados dos clientes, favoritos, catálogo, cofre nem outros projetos.

Contrato único: [BOOTSTRAP.md](../BOOTSTRAP.md). Os estados anteriores ficam no histórico Git, não são instruções a retomar.

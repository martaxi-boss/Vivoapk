# BOOTSTRAP — VivoAPK / Mega OTT / Jellyfin original

## 1. Ordem definitiva do proprietário — 30/11/2026

**Fazer exclusivamente a ligação direta e compatível do Mega OTT ao Jellyfin original, através do nosso DuckDNS. A experiência do cliente deve ser equivalente à do IPTV Smarters Pro ou XCIPTV: endereço, utilizador, palavra-passe e acesso automático aos conteúdos autorizados.**

Esta ordem tem precedência sobre todos os planos, experiências, decisões e instruções anteriores. O histórico não é uma lista de tarefas a retomar.

### Experiência obrigatória do cliente

1. Abrir a aplicação oficial Jellyfin.
2. Introduzir `https://serveriptv.duckdns.org`.
3. Introduzir o utilizador e a palavra-passe da subscrição Mega OTT.
4. Encontrar automaticamente canais de TV, filmes e séries, respetivas categorias, cartazes, logótipos, temporadas, episódios e guia TV quando disponíveis na origem.
5. Reproduzir no player original do Jellyfin, sem configurar um segundo leitor, lista M3U, endereço do fornecedor ou outra conta.

Não exigir que o cliente percorra o catálogo para importar as imagens. Não apresentar ícones genéricos quando a origem fornece cartazes. Não substituir imagens em falta por dados inventados.

## 2. Arquitetura única

```text
Mega OTT / Xtream autorizado
          |
          | autenticação, catálogo, metadados e fontes originais
          v
Conector mínimo compatível com Jellyfin
          |
          v
serveriptv.duckdns.org -> Jellyfin original
          |
          v
Aplicações oficiais Jellyfin
```

O DuckDNS é o endereço público único; não traduz APIs. O Jellyfin original não é um cliente Xtream nativo. A única adaptação admitida é a estritamente necessária para ligar as interfaces suportadas do Jellyfin à origem Mega OTT, mantendo a identidade e os direitos de cada subscritor.

Utilizar os mecanismos nativos de autenticação, catálogo/bibliotecas, metadados, TV em direto e fontes remotas que sejam compatíveis. O Jellyfin original gere a apresentação, pesquisa, favoritos, histórico, player e seleção de formatos suportados. O conector fornece dados e referências autorizadas, não implementa outro player.

Privilegiar DirectPlay e passagem dos bytes originais quando suportados pelo equipamento. Não impor codecs, resolução, FPS, bitrate, presets ou conversões. Se a app exigir adaptação, a decisão e reprodução pertencem ao motor original do Jellyfin. Não confundir ligação direta na experiência do utilizador com uma ligação Xtream nativa que o Jellyfin não oferece. Manter a passagem privada estritamente necessária para não revelar a origem Mega OTT; não guardar filmes, séries ou transmissões completos na VPS.

## 3. Proibições expressas

- Não criar nova APK, leitor, interface, painel, servidor de reprodução ou imitação de Smarters.
- Não alterar o núcleo Jellyfin, a Web original ou substituir DLL oficiais por DLL modificadas.
- Não recuperar nem reativar DLL antigas, protótipos, pilotos, experiências de encoder, fixtures, implementações de reprodução rejeitadas ou ideias abandonadas do histórico.
- Não voltar ao ciclo de testes sintéticos do player, comparações de FFmpeg, experiências de transcodificação ou afinações de cache como objetivo do trabalho. O player é o original da aplicação final.
- Não criar novas filas, serviços, caches ou sistemas paralelos para contornar um problema que as interfaces nativas já resolvem.
- Não aumentar armazenamento indiscriminadamente nem obrigar a descarregar todo o catálogo de imagens em disco.
- Não repetir etapas já concluídas sem uma falha concreta e verificável. Não tratar um resultado verde de CI como aceitação real pelo proprietário.

Não confundir a DLL do conector indispensável com as DLL do núcleo Jellyfin. Qualquer alteração futura ao conector deve limitar-se à compatibilidade de ligação e importação, e não reintroduzir os mecanismos antigos. A remoção de código redundante deve respeitar as dependências e o isolamento atuais; não desativar proteções de segurança para simplificar.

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

## 6. Segurança, manutenção e fonte de verdade

- Trabalhar exclusivamente em `martaxi-boss/Vivoapk`, branch operacional `vivoapk/authorized-http-media-20261126`, a partir da revisão comprovada. A main é o espelho de leitura por snapshot idêntico, sem merge de código antigo. Antes de alterar a instalação, confirmar recibo e hashes reais da VPS. O instalador já está pinado à nova release; não voltar a executá-lo por rotina.
- Preservar isolamento por conta, autorização Mega OTT, expiração/revogação, DNS específico Samsung/LG quando aplicável, credenciais privadas e mecanismos de recuperação. Nunca expor URLs do fornecedor ou segredos. Sem novo serviço, APK, leitor, Web modificada, core modificado ou ponte.
- A higiene r518 removeu 22/26 árvores desligadas; não recuperar material eliminado. r523/r524: cinco árvores de staging — `e837cc600b8742ed476aa572a33bed141920d45d` (plugin ativo), `7988e572bd520add3129b5110c0b81dce23a1fa2` (backend ativo), `505c6664139723c83835b7487039ec2183fdd054` (fallback imediato/recibo anterior), `1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4` e `68f6496116c3ebcc24b222ea716b14bfdd1efd0a` (dependências de recuperação). Zero pastas de staging órfãs ou temporárias, checkout de revisão e adaptador temporário removidos. Antiga pasta de compilação `jellyfin-auth` ausente. A pasta histórica `source` permanece por referência no serviço base, não é o backend ativo.
- **Regra de armazenamento do proprietário (01/12/2026):** Mega OTT conserva os conteúdos; VivoAPK é exclusivamente o conector autorizado; Jellyfin original apresenta e reproduz. Não armazenar ou fazer backup de canais, filmes, episódios ou streams. Só manter índice nativo indispensável, contas, favoritos, configuração e buffers transitórios limitados. Não criar um catálogo paralelo persistente no conector nem duplicar imagens desnecessariamente.
- **Higienização de snapshots concluída:** [r526](https://github.com/martaxi-boss/VPS/actions/runs/46709739820), REA exit 0 e completed=true; oito snapshots históricos de transações encerradas retirados (11.478.141.241 bytes lógicos); espaço livre observado de 9.300.221.952 para 22.864.945.152 bytes (+13.564.723.200). Recibo, plugin, recuperação da transação ativa e PIDs dos quatro serviços inalterados. DLL conector: 377.856 bytes. Mantidos manifestos, journals e pequenos ficheiros de controlo como evidência; snapshots retirados marcados, nunca tentar restaurá-los. A observação auxiliar REA teve settlement=unverifiable, mas os resultados internos de remoção e as verificações de identidade foram devolvidos integralmente.
- Retido apenas o snapshot completo da transação ativa, 3.063.766.433 bytes lógicos, para recuperação técnica enquanto a aceitação funcional estiver pendente. Uma pasta pre-restore histórica adicional permanece sem prova de redundância; não afirmar que foi eliminada. Inventário global r525 excedeu tempo limite; não certifica ausência de ficheiros media. O proprietário não autoriza acumular novas cópias completas: antes de outra implantação, verificar reserva e definir retenção mínima, retirar cópias redundantes após sucesso verificado. Não apagar dados ativos ou backups não classificados por tentativa.
- Proteção do instalador contra restauração de snapshot retirado ou em falta, antes de parar Jellyfin, em `e95e6d5935efbf3b459c6aa807818b8965b71998`; [118 verificações aprovadas](https://github.com/martaxi-boss/Vivoapk/actions/runs/46709981646). Alteração apenas no código de manutenção GitHub; nenhuma reinstalação, alteração do plugin ou reinício. O adaptador instalado continua o registado na secção 4.
- Nome herdado `jellyfin-pink.service` é o Jellyfin original ativo; não remover. Não apagar dados dos clientes, favoritos, catálogo nativo ativo, cofre nem outros projetos.
- O histórico Git e [arquivo de higiene](docs/ARQUIVO.md) são exclusivamente evidência/recuperação autorizada, nunca instruções de implementação. Manter apenas estado atual, contrato e próxima ação neste Bootstrap.

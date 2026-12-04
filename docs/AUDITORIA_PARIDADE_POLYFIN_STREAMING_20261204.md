# Auditoria de paridade Polyfin / Jellyfin / VivoAPK — 04/12/2026

Escopo: comparação direta de blobs e diferenças funcionais, sem mutação do runtime. Referência Polyfin v0.101.1, commit 0d5f5adbf1f13b9355c74187268a9356531df80e. VivoAPK candidato 2d21b37d855bcf1b7c25bb03dfab264c074f6f06; produção última comprovada c08eab1a6a01437e3be9d70e17915c0b487157ec. Não confundir compilação com compatibilidade integral. Não instalar automaticamente.

## Identidade dos componentes

| Diretório | Ficheiros originais | Alterados | Adicionados | Removidos |
|---|---:|---:|---:|---:|
| jellyfin | 525 | 19 | 9 | 0 |
| playback | 118 | 8 | 4 | 0 |
| iptv | 50 | 17 | 11 | 0 |
| library | 274 | 15 | 6 | 0 |
| accounts | 83 | 3 | 2 | 0 |
| source | 28 | 2 | 0 | 0 |
| media | 15 | 0 | 0 | 0 |
| xmltv | 8 | 0 | 0 | 0 |
| Total | 1101 | 64 | 32 | 0 |

Comparação por SHA de todos os ficheiros imediatos nestes oito diretórios, não de todo o repositório recursivo. Não equivale a uma cobertura de testes. Os ficheiros originais decide.go, convert.go, remux.go e media/* estão intactos; as adaptações playback mudam a entrega e a admissão, não demonstram por si falha do motor de codecs.

## P0 — Live TV/EPG: apresentação e contrato

As declarações de rotas LiveTv do Polyfin são preservadas, incluindo Channels, Programs GET/POST, Recommended e GuideInfo; Jellyfin oficial LiveTvController.cs também tem addCurrentProgram=true por defeito. PlaybackInfo GET/POST e Sessions/Playing, Progress, Stopped mantêm as rotas nativas. [Jellyfin LiveTvController](https://github.com/jellyfin/jellyfin/blob/master/Jellyfin.Api/Controllers/LiveTvController.cs) (blob 1c570daf21a4d72472ffae840c908c7d61a3eda3); [MediaInfoController](https://github.com/jellyfin/jellyfin/blob/master/Jellyfin.Api/Controllers/MediaInfoController.cs) (blob aa942e76428c0711d2d0f24da5db339c1fa260c7c). Paridade das rotas inspecionadas não é equivalência completa dos DTOs.

liveChannels (jellyfin/livetv.go, linhas 362–420) resolve a página, regista canais, lê estado e pede airing quando CurrentProgram não foi desativado; erro do EPG impede a resposta de canais. O patch 8493d4a troca o plano SQL de curto alcance comercial pela janela materializada e mantém a autorização/generation. Consulta SQL e teste de serviço a 7611 canais são evidência parcial, não a latência do HTTP completo. Fecho: GET Channels sem Limit, com/sem CurrentProgram, canais sem EPG, paginação, favoritos, GET/POST Programs e Recommended com as formas das apps; medir latência total, JSON/contagens, RAM, timeouts e isolamento. Se houver degradação de EPG, não mascarar recusas de autorização. Não modificar o login.

## P0 — Incompatibilidade de estabilidade HLS comprovada no código

Polyfin original: liveLink em jellyfin/livetv.go produz URL com nome e target codificado, assinado. VivoAPK: liveLink linhas 1330–1347 chama Signer.SealLink para cada target em cada reescrita e usa nome opaco. SealLink em playback/grants.go gera nonce rand.Read novo em cada chamada (AES-GCM); o teste TestVivoAPKSealedHLSLink exige que duas chamadas do mesmo grant/target tenham resultados distintos. Portanto, quando uma playlist HLS é recarregada com segmento e grant idênticos, o URI reescrito muda, mesmo se o fornecedor mantiver o URI. liveFile reutiliza o token ao reescrever a playlist seguinte.

RFC 8216, secção 6.3.4 (https://www.rfc-editor.org/rfc/rfc8216.html#section-6.3.4): recomenda validar a estabilidade de URI e byte range para a mesma sequência entre recarregamentos e parar se mudarem. É uma incompatibilidade de protocolo demonstrável pela implementação, não prova de que tenha causado o loading Android observado. A correção SQL 8493d4a e o candidato 2d21b37 não a corrigem: blobs jellyfin/livetv.go 8b65c903d8b0f12e8a8d96da4076dd416bc50648 e playback/grants.go bd03c79ce492c5b726fdd73286f975ccc3a3cd17 são idênticos à produção c08eab1.

Fecho necessário: manter identificador opaco estável para o mesmo segmento/target enquanto o grant da reprodução estiver válido, sem expor origem, sem reutilizar nonce GCM inseguramente, sem retirar autenticação, sem alargar direitos e sem armazenamento persistente de media. Usar construção criptográfica revista ou mapeamento de identificadores por reprodução com limites, expiração e limpeza; decidir implementação após avaliação. Teste HTTP de playlist deslizante com segmentos sobrepostos, EXT-X-MEDIA-SEQUENCE, byte ranges, mapas, áudio e chaves quando autorizado; verificar identidade dos URI, entrega dos bytes, rejeição de adulteração, grant diferente e revogação. O teste de cifra isolado atual não substitui esse teste.

## P1 — Transporte, quotas e continuidade

- Playback adapta dash.go, feed.go, grants.go, holds.go, live.go, relay.go, service.go, tosource.go. Redirectable/ToSource recusam envio direto ao fornecedor comercial (requisito de privacidade). O relay não implica transcode. Validar o perfil de rede VPS e custo efetivo do proxy.
- subscription_connections.go agrupa operações HTTP físicas por subscrição em DNS normal/Smart TV, espera no máximo 2 s, mantém slot até EOF/Close, retorna erro de pressão quando saturado. TestSubscriptionPhysicalConnections confirma admissão, cancelamento e libertação; TestSubscriptionQuotaAcrossOrigins confirma reserva lógica. ErrSlotsInUse inclui ErrLiveRefused, não se demonstrou defeito de classificação nessa passagem. Falta evidência combinada de reprodução HLS sustentada (playlist, áudio, segmentos simultâneos, reabertura e mudança de canal) com 1 e múltiplas ligações autorizadas; não aumentar quotas nem retirar guardas. Testar origem lenta, jitter e reconexão, medir erros HTTP 503 locais vs origem.
- source/fetch.go impede spawn paralelo e ligação idle quando Location.Serial; source/source.go usa cooldown de 250 ms para pressão da quota. jellyfin/prepare.go impede pré-carregamento comercial. São diferenças intencionais para quota e espaço; medir início, seek e velocidade sustentada comparativamente, sem concluir que são defeitos sem medições.
- Confirmar originais Direct Play/remux/transcode, formatos MPEG-TS/HLS/fMP4, áudio/legendas, Range e seek VOD, Stop e revogação, preservação de resolução/bitrate, erros de rede. Capturar latência até primeiro frame, descontinuidades, duração reproduzida, transcodes, bytes e carga CPU/RAM. Utilizar fixtures próprias e subscrições autorizadas, nunca expor DNS/credenciais.
- A classificação/identidade EPG e paginação têm lacunas independentes já registadas. Não inventar programas ou agrupamentos; não abrir nova arquitetura.

## Decisão

Comparativo documenta uma divergência HLS específica ainda não corrigida e lacunas de evidência de ponta a ponta. Não alterar o motor original, não reinstalar ou reiniciar a VPS, não remover segurança de origem ou limites do fornecedor. Consolidar correções demonstradas e regressões na próxima validação integrada, seguida de smoke do pacote exato e aceitação real por cliente Jellyfin. Não afirmar streaming 100% ou falha zero sem medições; indisponibilidade da origem/rede não é controlável pelo conector.

Nenhuma alteração de código executável, instalação ou teste real nesta auditoria documental.

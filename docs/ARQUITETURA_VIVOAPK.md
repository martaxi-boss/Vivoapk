# Arquitetura operacional — Jellyfin original e Mega OTT

Atualizada em 30/11/2026 após a instalação r508. Ver o [manifesto de produção](ESTADO_PRODUCAO.md) e o [contrato](../BOOTSTRAP.md).

```text
Apps oficiais Jellyfin
  serveriptv.duckdns.org + utilizador/password Mega OTT
       | HTTPS / API oficial Jellyfin
       v
Nginx -> Jellyfin 12.4 original (jellyfin-pink.service)
       | plugin VivoAPK: autenticação, fonte e catálogo por subscrição
       | socket Unix privado; sem endereço Xtream público
       v
Backend VivoAPK (vivoapk-backend.service) -> Mega OTT / Xtream
       | DNS geral ou Samsung/LG, conforme a origem autorizada
       | catálogo, metadados, EPG e bytes do conteúdo autorizado
       v
Jellyfin: Filmes / Séries / Live TV; player original
```

O nome de domínio público não substitui a API Xtream, nem traduz protocolos. A ponte faz a autenticação e obtém catálogo e referências de conteúdos; não descarrega filmes ou séries completos para disco. O Jellyfin guarda metadados, imagens e dados normais de biblioteca. O fluxo de vídeo passa pela VPS sem revelar o endereço do fornecedor. Para DirectPlay compatível, o endpoint original de streaming remoto do Jellyfin entrega os bytes autorizados; para clientes que não o suportam, o Jellyfin escolhe reprodução HLS/remux/transcodificação nativa. Não forçar H.264, HEVC, resolução ou fps.

O plugin utiliza os contratos nativos de autenticação, canais, Live TV e fontes; inclui proteção de URLs, identidade e sessões. A política experimental já aprovada de janela HLS está ativa para impedir acumulação de segmentos (decoração da interface ITranscodeManager, sem patch do núcleo). É uma adaptação nossa, não uma opção normal do Jellyfin; não intervém no DirectPlay. A lógica de catálogo continua a utilizar classes com nomes herdados de piloto, com reservas de até 64 subscrições e famílias de origem distintas, e uma sincronização de bibliotecas nativas. Esses nomes não representam uma APK ou outro servidor, mas o código histórico partilhado não deve ser eliminado sem verificar dependências.

O painel Mega OTT continua a gerir subscrições. Não presumir revogação imediata de todos os logins: a proteção da media valida autorização, mas o monitor periódico de entitlements tem configuração independente. Verificar a configuração real no relatório da auditoria.

O produto não necessita de Chromium headless, Playwright, dotnet SDK nem ferramentas de teste durante a reprodução. As ferramentas Ferrari/REA apenas entregam instruções administrativas; não participam no fluxo do cliente. Manter as dependências comuns de outros projetos, não instalar nem desinstalar motores globais por inferência.

**Limites atuais:** os cinco formatos confirmados (H.264, H.265, AAC, MPEG-TS, MP4) não exigem uma conversão universal. A compatibilidade efetiva depende da app/dispositivo. O catálogo integral e DirectPlay Live TV em aparelhos físicos permanecem por confirmar. Não usar registos antigos de core adaptado como prova de stock.

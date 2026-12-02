# Implementação corrente — referência Polyfin v0.100.1

A ordem de 02/12/2026 em BOOTSTRAP é vinculativa. Esta revisão corrige divergências antes de qualquer implantação. Referência imutável: [Polyfin v0.100.1](https://github.com/moodiness/polyfin/tree/v0.100.1), árvore 6ef232102a6a6886d6a643713fddb3be09f8895a, MIT.

| Componente | Referência e alteração | Estado/limitação |
|---|---|---|
| Importação Xtream | [fetch.go](https://github.com/moodiness/polyfin/blob/v0.100.1/internal/iptv/fetch.go): 400 MiB/400 mil títulos; Live 100 MiB/100 mil canais, 10 mil categorias, cinco minutos | Mantido. Transporte sem redirects e origem autorizada. |
| Detalhes | [vodserve.go](https://github.com/moodiness/polyfin/blob/v0.100.1/internal/iptv/vodserve.go): 7 dias, 16 MiB; detalhes ao abrir, invalidação por versão | Repostos TTL e tamanho. A cache RAM pode expulsar antes; detalhe válido pode ser servido sem retenção. |
| Memória | [memlimit.go](https://github.com/moodiness/polyfin/blob/v0.100.1/cmd/polyfin/memlimit.go) e testes originais MIT; [configuração](https://github.com/moodiness/polyfin/blob/v0.100.1/docs/configuration.md#memory-limit) | Código original adaptado só na aplicação da quota. GOMEMLIMIT tem precedência; caso contrário metade do cgroup, share 1/32 a 1. |
| Catálogo/guia | [vodserve.go](https://github.com/moodiness/polyfin/blob/v0.100.1/internal/iptv/vodserve.go) usa SQL; VivoAPK conserva snapshots compactos e índices em RAM | Eliminados caps fixos de 96/160 MiB e número de partes; pool comum = 30% de 4 GiB x share (aprox. 1,2 GiB máximo), inclui catálogo, detalhes, guia e reservas de remux. Sem SQL novo. Evicção por cache e leases preservados; capacidade insuficiente é falha explícita, nunca truncamento. |
| Reprodução | [Polyfin playback](https://github.com/moodiness/polyfin/tree/v0.100.1/internal/playback), [limites de conversão](https://github.com/moodiness/polyfin/blob/v0.100.1/docs/transcoding.md#video-conversions-at-once) | Polyfin não limita remux como conversão de vídeo; retirado cap fixo de dois remux. Cada grant reserva o ring de 32 MiB no mesmo pool; mantém limites reais de conexões da subscrição, maxGrants e proteção global de origem. |
| Web | [Dockerfile](https://github.com/moodiness/polyfin/blob/v0.100.1/Dockerfile) | Jellyfin Web 12.4 oficial intacto, extraído em runner, sem arrancar servidor Jellyfin. |

A proporção de retenção segue a escala original do Polyfin mas é uma adaptação necessária, pois o catálogo não está em SQL. O pool não mede todo o heap: descodificação/arrays transitórios, referências em resposta, estado, estruturas de sessões, imagens, FFmpeg e buffers de rede ficam fora. Não é limite RSS, nem prova de capacidade com múltiplos clientes. Definir orçamento de serviço real antes da implantação; GOMEMLIMIT=off ou ausência de cgroup finito deixa a escala integral, tal como o Polyfin. Não retirar outros limites protetores de forma cega.

## Estado de compatibilidade
Descoberta, login, catálogo/EPG, detalhes, imagens, histórico e relay implementados parcialmente e com contratos locais anteriores. Ainda não há paridade de handlers Jellyfin, análise VOD Range (MP4 com índice final), HLS master/fMP4, fallback VOD nem prova de perfis oficiais. O remux anterior é H264 copiado e áudio AAC copiado/convertido, limitado a TS live; o ring individual de 32 MiB, máximo segmento 12 MiB e demais guardas são divergências pré-existentes ainda a rever pela implementação original. Não são limites comprovados do Mega OTT. Sem converter vídeo por defeito, sem prometer latência zero. Não certificar o fallback até testes reais.

## Evidência e CI
- [CI anterior verde #46783261483](https://github.com/martaxi-boss/Vivoapk/actions/runs/46783261483): binário 7 647 394 bytes, Web 57 737 649 bytes; teste de 235 mil registos gerados (não Mega OTT), catálogo retido 65 548 040 bytes, RSS de pico do comando 149 888 KiB.
- [CI #46783730752](https://github.com/martaxi-boss/Vivoapk/actions/runs/46783730752): exit 1 após go vet, antes de testes FFmpeg, sem saída de command -v. A revisão atual torna explícitas as versões e instala FFmpeg apenas no runner descartável se faltar. Causa exata anterior não certificada.
- Novos testes: plano de memória/cgroups original, orçamento e libertação, admissão de três remux quando há recursos; ainda aguardam CI. A suite de media local não substitui aceitação real.
- [Implementação e provas anteriores completas](https://github.com/martaxi-boss/Vivoapk/blob/bc27b56683811d96f518c716b643199eb73a3f6d/docs/IMPLEMENTACAO_20261202.md), preservadas como histórico.

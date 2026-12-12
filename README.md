# VivoAPK — Jellyfin original

**Único ramo operacional: `main`.**

**Produção — 12/12/2026:** fonte instalada `a5510e5d669d3e68712138b788a9fe4fc4ab0d4b`, árvore nativa `7b8b491794afec893fb375c4b1d56ebcf5ab26d8`, binário SHA256 `284fce68d5233d1a58c13f471a560cf1e30911ff076a4055acd0891243569697`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48907865410) 6/6 PASS. [Instalação controlada Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48912138245) 10/10 PASS às 01:21:05 UTC: binário ativo, HTTPS, apresentação Web Canais, contas, catálogo, configuração, serviços e recuperação preservados; temporários removidos. 189007 filmes, 71872 séries, 13680 canais, zero EPG, 1 conta e 2 dispositivos antes/depois iguais. Auditoria independente e validação de alinhamento solicitadas. Aceitação real da nova versão pendente; áudio ainda sem causa confirmada. Único ramo operacional `main`.

**Higiene anterior à instalação — 11/12/2026:** [auditoria de caminhos](https://github.com/martaxi-boss/VPS/actions/runs/48863365758) 10/10 e [higiene física](https://github.com/martaxi-boss/VPS/actions/runs/48864675257) 6/6; retirados 113 pedidos, 11 workflows, 32 scripts/testes e 42 branches históricas comuns do PINK. Duas referências reservadas de assinatura/custódia preservadas. Não confundir estas medições com auditoria da nova versão.

**Apresentação Live TV:** a versão instalada aplica a rota nativa Canais (`tab=2`) e apresentação Mega OTT (Live TV) no ponto de extensão Web do Polyfin. O leitor e bundles oficiais Jellyfin mantêm-se. Validação de navegação simulada e atualização/reinício/recuperação PASS; clientes nativos independentes ainda pendentes.

**Aceitação histórica Android da versão anterior — 11/12/2026:** capturas do proprietário confirmam Mega OTT (Live TV), página Canais sem seletor Programas, total 7647, paginação 1–100 e 2301–2400, logótipos e imagem de vídeo no leitor original. Filmes/Séries continuam acessíveis. Não inferir estabilidade contínua, áudio ou libertação das ligações de capturas estáticas. Restantes clientes independentes pendentes. Observações para revisão: Filmes com filtro ativo (936 resultados); Séries com 65995 resultados e títulos visualmente repetidos, possivelmente variantes do fornecedor, não eliminar sem confirmação. O indicador do leitor 00:08/00:11 não comprova falha ou estabilidade. [Regressão adicional aprovada](https://github.com/martaxi-boss/Vivoapk/actions/runs/48887448693). Nenhuma alteração ao executável nesta ronda.

[Contrato vigente](BOOTSTRAP.md) · [Manifesto de produção](docs/CANDIDATO.json) · [Estado efetivo](docs/ESTADO_PRODUCAO.md) · [Arquivo e recuperação](docs/ARQUIVO.md).

O único núcleo executável é `third_party/polyfin-core/cmd/polyfin` (Polyfin v0.101.1, MIT). O antigo bridge não faz parte da árvore operacional. A VPS utiliza o pacote publicado de hash exato, não um checkout. Não criar ramos adicionais, não instalar um candidato não validado e não reintroduzir o backend antigo.

**Versão atual:** imagens e grupos comerciais, ordem da resposta do fornecedor e mecanismos originais de reprodução Polyfin v0.101.1. As alterações adicionais de áudio foram retiradas. Aceitação no telemóvel e causa da falha de áudio pendentes.

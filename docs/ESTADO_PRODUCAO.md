# Estado efetivo — VivoAPK — 12/12/2026

**Produção — 12/12/2026:** fonte instalada `b4e981e29e9a9b410dda0d5bea100f3af646a748`, árvore nativa `6d9d4683d0a30c82b20a5a2251421fda07db8f7f`, binário SHA256 `fd9aca1b49d82c610f8aa338674fa0cb8e084c451dd1e77073cb02a72b89511d`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48978426147) 6/6 PASS. [Instalação e higiene Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48982498720) 19/19 PASS às 13:57:07 UTC, recibo 16620820371: binário ativo, HTTPS, três painéis, contas, configuração, catálogo e recuperação preservados; zero aliases, caminhos antigos e staging. Recuperação e3bbd2a disponível. Pedido de instalação retirado. [Auditoria independente 21/21 PASS](https://github.com/martaxi-boss/VPS/actions/runs/48982678990), recibo 16619689005 às 13:58:55 UTC. [Alinhamento GitHub PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/48982773236); pedidos concluídos retirados. Aceitação física pendente; orientação experimental excluída.

## Identidade

- Fonte: `b4e981e29e9a9b410dda0d5bea100f3af646a748`; árvore `6d9d4683d0a30c82b20a5a2251421fda07db8f7f`.
- SHA256 ZIP: `f83691acf52346a3ea702ee1cb2ca82bd430e78baf36e8fbf525f2948b2b2ed7`; binário `fd9aca1b49d82c610f8aa338674fa0cb8e084c451dd1e77073cb02a72b89511d`, 63074464 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata e3bbd2a verificada. [Manifesto](CANDIDATO.json) · [Instalação](RECIBO_INSTALACAO.json).

**Validação VOD pós-instalação — 12/12/2026, 16:21 UTC:** [CI 48994357697](https://github.com/martaxi-boss/Vivoapk/actions/runs/48994357697) 3/3 PASS. Os registos confirmam filme MKV/SUBRIP e episódio MP4/MOV_TEXT com 12 legendas e duas faixas de áudio, seleção de índices, leitura Range e três testes originais do Polyfin aprovados. Prova sintética do servidor, não da apresentação no Android. Nenhum novo binário instalado; a árvore nativa mantém-se idêntica à última instalação. A falha real reportada permanece aberta; a próxima aceitação requer o mesmo título autorizado no leitor integrado e no reprodutor Web oficial, sem reinstalar nem modificar APK. O ensaio de orientação continua fora do executável. O erro de configuração do workflow 48994312038 foi corrigido e o histórico conservado.

## Aceitação

Native Web home asynchronous loaded branded tile caption suppression, tested in Chromium; authorized native failed VOD image recovery, tested with movie native 404 and actual poster bytes/ETag, episode failed origin and series poster; preserve native panels, single refresh and original player. Orientation experiment not integrated. Catálogo antes/depois: 49730 filmes, 11758 séries, 12066 canais, zero EPG, uma conta e três dispositivos. Sem alteração durante o deploy. O teste nativo demonstrou HTTP 404 sem fallback, zero pedidos ao fornecedor para o backdrop de filme, e retorno dos bytes/ETag do poster com recuperação. Chromium verificou DOM assíncrono e estilos calculados. Aceitação física Android/Web de aparência e Continuar a ver pendente; não alterar reprodução, áudio ou legendas. O protótipo de orientação permanece offline.

## Histórico

A captura Android de 12:37 mostrou TV ao vivo correto, título redundante e capas pretas. O candidato e3bbd2a foi rejeitado nessa aceitação visual, e os ensaios seguintes 48975740825 e 48976709743 falharam até à prova diferencial aprovada 48978426147. Recibos da instalação anterior em [archive/e3bbd2a](archive/e3bbd2a). Não executar pedidos antigos.

Nota de auditoria: a condição textual suplementar do pedido histórico tinha uma conjunção demasiado permissiva. O hash obrigatório exato do JavaScript local e público passou. A inspeção independente do blob b3850e04ae7313c72d7c33ce0df24f77d2d26494 confirmou os 14 marcadores e ausência do seletor antigo. A instalação verificou estritamente ambas as condições. Pedido retirado; não reexecutar.

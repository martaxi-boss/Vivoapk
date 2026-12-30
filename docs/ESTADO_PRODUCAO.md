# Estado do VivoAPK em 30 de dezembro de 2026

O processo ativo, a cópia em disco e a publicação de 82fcd73 têm o mesmo SHA-256. A auditoria de 30 de dezembro confirmou as 24 verificações, incluindo recuperação de 039d9e3, PostgreSQL, serviço, Web local e pública, ausência de unidades e caminhos antigos e consulta de legendas em leitura.

- [Validação e publicação 6/6](https://github.com/martaxi-boss/Vivoapk/actions/runs/51191788914)
- [Atualização de 23 de dezembro](https://github.com/martaxi-boss/VPS/actions/runs/51213802397). O ficheiro de prova original expirou. A confirmação atual baseia-se na verificação independente do processo.
- [Auditoria independente de 30 de dezembro](https://github.com/martaxi-boss/VPS/actions/runs/52818970572)
- [Manifesto ativo](CANDIDATO.json) e [resultados dos ensaios](RECIBO_CONSOLIDACAO.json)

## Legendas

O MKV de controlo tinha um SRT português guardado na faixa 6. No episódio MP4, as faixas portuguesas 21 e 22 estavam pendentes no índice. Havia 200 e 213 entradas parciais, respetivamente. A faixa 34 estava localizada, com uma entrada na extração parcial. As três faixas não tinham SRT completo guardado. A sequência técnica era vídeo, cinco áudios, trinta legendas e uma imagem ou vídeo final. A prova de desempenho de 82fcd73 não incluía esse último elemento.

A versão ativa usa SubRip externo por ID estável quando existe extração integral com texto. Os controlos de integridade e os seis cenários de media sintética não certificam a apresentação no telemóvel. A troca entre faixas, a sincronização em reprodução real e a aceitação noutros clientes continuam por confirmar. Não reinstalar pedidos anteriores.

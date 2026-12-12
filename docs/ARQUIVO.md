# Histórico — NÃO EXECUTAR

A única referência operacional é `main` ([manifesto](CANDIDATO.json)). Os relatórios anteriores foram deslocados para [archive/pre-main-20261205](archive/pre-main-20261205); são históricos, não ordens de serviço. Os commits dos ramos anteriores ficam preservados na ancestralidade da consolidação, com inventário em [RAMOS_RETIRADOS.json](archive/RAMOS_RETIRADOS.json). As releases verificadas e recibos de recuperação ficam preservados. Os testes nativos atuais de segurança, contrato e media mantêm-se; resultados antigos não são critérios ativos de instalação.

Recuperação imediata: [e3bbd2a](archive/e3bbd2a/CANDIDATO.json), versão anterior preservada pela instalação 48982498720. As recuperações anteriores e o pacote Web oficial continuam preservados. Registos anteriores não são instruções de execução.

## Inventário de releases — 12/12/2026 (classificação, sem eliminação)

Das 21 releases observadas, 15 estão na cadeia vigente do manifesto (pacote ativo, recuperações e Web oficial). Preservar as 15. As outras seis não são candidatas operacionais:

| Revisão | Classificação | Bytes dos assets | Decisão |
|---|---|---:|---|
| 8befc27 | Candidato nativo incorporado em ad8e7e5, sem instalação separada, conforme [Bootstrap arquivado](archive/ad8e7e5/BOOTSTRAP.md) | 22498036 | Revisão de retenção; preservar proveniência |
| aab628a | Teste nativo anterior dos painéis, não na cadeia vigente | 22497586 | Revisão de retenção; instalação não comprovada |
| a0f085a | Bridge histórico efetivamente instalado em 03/12, [auditoria](archive/pre-main-20261205/AUDITORIA_FINAL_GITHUB_20261203.md) | 5464693 | Preservar evidência histórica; nunca executar |
| 7b8f8e1 | Pacote bridge histórico | 3844390 | Revisão de dependências/recuperação histórica |
| 3d2e7b4 | Pacote bridge histórico | 5464067 | Revisão de dependências/recuperação histórica |
| d2c81da | Pacote bridge histórico | 3842698 | Revisão de dependências/recuperação histórica |

Total das seis: 63611470 bytes; fora da cadeia atual não significa automaticamente eliminável. 145 artefactos Actions, 624089872 bytes, 112 com nomes de famílias anteriores (68 auth e 44 regular candidate); não apagar por nome, cor do run ou idade antes de cruzar recibos, proveniência e licenças. Não são ordens de instalação. O conector nesta sessão não disponibiliza eliminação de releases/artefactos nem administração da proteção main. Não criar workflows de eliminação ou pedidos remotos para contornar esta limitação.

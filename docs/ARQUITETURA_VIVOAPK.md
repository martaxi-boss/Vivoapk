# Arquitetura pretendida — Mega OTT → interface mínima → aplicação Jellyfin

O [BOOTSTRAP](../BOOTSTRAP.md) é o contrato obrigatório. A nova arquitetura é pretendida, não instalada.

```text
Aplicação oficial Jellyfin (cliente)
    HTTPS: serveriptv.duckdns.org
    API Jellyfin compatível
            ↕
VivoAPK — interface autónoma mínima de tradução
    sessão autorizada + catálogo sob pedido + passagem de media
            ↕
Mega OTT — Xtream Codes
```

Não existe chamada a um servidor oficial do Jellyfin nesta arquitetura. O conector responde ao protocolo público Jellyfin. A implementação independente do Polyfin é referência, não instalação obrigatória. Estudar a descoberta, autenticação, DTOs, paginação, imagens, bibliotecas, EPG e reprodução reais. A base de dados de contas e catálogo de Polyfin não constitui prova de funcionamento sem persistência. O objetivo é limitar o estado ao indispensável, manter autorização, IDs estáveis e cobertura das aplicações; informar qualquer necessidade de persistência adicional antes de introduzi-la. A passagem protege a origem e não baixa a qualidade quando o cliente suporta o formato. O custo de rede, RAM e eventuais conversões indispensáveis deve ser explicitado.

**Produção anterior (congelada):** Nginx → Jellyfin 12.4 → plugin → socket Unix → backend VivoAPK → Mega OTT. O recibo r542 permanece ativo segundo r546. r545 foi bloqueada antes da ativação. Nenhum componente novo instalado. Preservar até migração segura, sem voltar a corrigir a arquitetura antiga por rotina. Higienização física parcial confirmada pelo proprietário em 02/12: snapshot r539 retirado, 3,28 GiB libertados; recuperação ativa preservada. Restantes resíduos sujeitos à verificação de dependências. Ver [ESTADO_PRODUCAO.md](ESTADO_PRODUCAO.md) para hashes e provas.

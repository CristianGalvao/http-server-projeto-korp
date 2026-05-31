
Projeto Korp - Infraestrutura e Monitoramento
Este projeto demonstra a implementação de uma aplicação Go monitorada por Prometheus e visualizada no Grafana, com toda a infraestrutura automatizada via Ansible e orquestrada por Docker.

Arquitetura do Projeto
A solução foi desenhada com foco em Modularidade, Escalabilidade e Observabilidade.

Aplicação: Servidor HTTP em Go.

Orquestração: Docker & Docker Compose.

Monitoramento: Prometheus (Coleta) + Grafana (Visualização).

Automação (IaC): Ansible para provisionamento e deploy.


Go (Golang): Linguagem utilizada para a criação do servidor HTTP de alta performance.

Docker: Utilizado Multi-Stage Build para criar imagens leves e seguras com Alpine Linux.

Ansible: Utilizado para automatizar a configuração do ambiente e o deploy da aplicação.

Prometheus: Implementado via modelo Pull para coleta de métricas em tempo real.

Grafana: Utilizado para análise de dados e criação de dashboards.

Como executar o projeto
Pré-requisitos
Ansible instalado.

Docker e Docker Compose instalados no servidor de destino.

Passo 1: Provisionamento e Deploy
Navegue até a pasta ansible/ e execute o playbook:

Bash
ansible-playbook -i inventory.yml playbook.yml --ask-become-pass
Este comando irá garantir que o ambiente esteja configurado, copiar os arquivos necessários e subir os containers em modo detach.

Passo 2: Acessando os Serviços
Após o deploy, você pode acessar:

Aplicação: http://localhost:8080

Prometheus: http://localhost:9090

Grafana: http://localhost:3000 (Login padrão: admin/admin)

Monitoramento
Para visualizar as métricas:

No Grafana, adicione o Prometheus como Data Source usando a URL http://prometheus:9090.

Utilize queries PromQL para visualizar o desempenho:

Taxa de requisições: rate(projeto_korp_requests_total[1m])

Uso de memória: go_memstats_alloc_bytes
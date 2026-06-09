# Proposta de estrutura de banco mais logica

Este documento descreve apenas a **estrutura proposta do banco**, de forma objetiva:

- quais tabelas existem;
- quais campos cada tabela tem;
- quais campos se relacionam com quais tabelas;
- quais tabelas substituem partes confusas do modelo atual.

## 1. Estrutura geral

O modelo proposto fica dividido nestes blocos:

- administrativo;
- usinas e instituicoes atendidas;
- ativos e sensores;
- leituras e telemetria;
- metricas e consolidados;
- eventos e ocorrencias;
- manutencao;
- usuarios e permissoes;
- dashboards.

## 2. Relacoes principais

- `empresas -> usinas`
- `usinas -> instituicoes`
- `usinas -> ativos`
- `ativos -> sensores`
- `sensores -> leituras_sensores`
- `usinas -> medidores`
- `medidores -> grandezas_medidor`
- `medidores -> leituras_medidores`
- `usinas -> metricas`
- `instituicoes -> metricas`
- `metricas -> valores_metricas`
- `usinas -> eventos`
- `eventos -> ocorrencias_eventos`
- `usinas -> manutencoes`
- `manutencoes -> custos_manutencao`
- `manutencoes -> anexos_manutencao`
- `empresas -> usuarios`
- `usuarios -> permissoes_usuario`
- `usinas -> dashboards`
- `dashboards -> widgets`

## 3. Tabelas propostas

### 3.1 Administrativo

#### `empresas`

Campos:

- `id`
- `nome`
- `nome_fantasia`
- `documento`
- `cidade`
- `estado`
- `status`
- `created_at`
- `updated_at`

Relacionamentos:

- `usinas.empresa_id -> empresas.id`
- `usuarios.empresa_id -> empresas.id`

#### `usuarios`

Campos:

- `id`
- `empresa_id`
- `nome`
- `email`
- `usuario`
- `senha_hash`
- `tipo_usuario`
- `status`
- `tema`
- `deve_alterar_senha`
- `created_at`
- `updated_at`

Relacionamentos:

- `empresa_id -> empresas.id`
- `permissoes_usuario.usuario_id -> usuarios.id`
- `manutencoes.created_by_usuario_id -> usuarios.id`
- `custos_manutencao.created_by_usuario_id -> usuarios.id`
- `anexos_manutencao.uploaded_by_usuario_id -> usuarios.id`
- `ocorrencias_eventos.reconhecido_por_usuario_id -> usuarios.id`

#### `permissoes_usuario`

Campos:

- `id`
- `usuario_id`
- `tipo_recurso`
- `recurso_id`
- `papel`
- `pode_visualizar`
- `pode_editar`
- `ordem_preferida`
- `created_at`
- `updated_at`

Relacionamentos:

- `usuario_id -> usuarios.id`

Observacao:

- `tipo_recurso` define a qual tabela o `recurso_id` pertence, por exemplo: `usina`, `dashboard`, `widget`, `ativo`, `instituicao`.

### 3.2 Usinas e instituicoes

#### `usinas`

Campos:

- `id`
- `empresa_id`
- `nome`
- `codigo`
- `descricao`
- `cidade`
- `estado`
- `latitude`
- `longitude`
- `potencia_instalada_kwp`
- `data_inicio_operacao`
- `status`
- `timezone`
- `created_at`
- `updated_at`

Relacionamentos:

- `empresa_id -> empresas.id`
- `instituicoes.usina_id -> usinas.id`
- `ativos.usina_id -> usinas.id`
- `medidores.usina_id -> usinas.id`
- `metricas.usina_id -> usinas.id`
- `eventos.usina_id -> usinas.id`
- `manutencoes.usina_id -> usinas.id`
- `dashboards.usina_id -> usinas.id`

#### `instituicoes`

Campos:

- `id`
- `usina_id`
- `nome`
- `codigo_cliente`
- `tipo`
- `documento`
- `cidade`
- `estado`
- `status`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `contratos_atendimento.instituicao_id -> instituicoes.id`
- `metricas.instituicao_id -> instituicoes.id`

#### `contratos_atendimento`

Campos:

- `id`
- `usina_id`
- `instituicao_id`
- `data_inicio`
- `data_fim`
- `percentual_atendimento`
- `tipo_compensacao`
- `demanda_contratada_kw`
- `observacoes`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `instituicao_id -> instituicoes.id`

### 3.3 Ativos e sensores

#### `ativos`

Campos:

- `id`
- `usina_id`
- `tipo_ativo`
- `nome`
- `codigo`
- `numero_diagrama`
- `fabricante`
- `modelo`
- `numero_serie`
- `status`
- `descricao`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `sensores.ativo_id -> ativos.id`
- `manutencoes.ativo_id -> ativos.id`

Observacao:

- Esta tabela substitui a separacao excessiva de equipamentos por varias tabelas de cadastro. Inversor, string box e estacao meteorologica podem morar aqui.

#### `sensores`

Campos:

- `id`
- `ativo_id`
- `nome`
- `codigo`
- `tipo_sinal`
- `unidade_medida`
- `origem_externa`
- `datapoint_id`
- `datapoint_nome`
- `fator_conversao`
- `acumulativo`
- `reseta_diariamente`
- `status`
- `created_at`
- `updated_at`

Relacionamentos:

- `ativo_id -> ativos.id`
- `leituras_sensores.sensor_id -> sensores.id`
- `grandezas_medidor.sensor_id -> sensores.id`
- `eventos.sensor_id -> sensores.id`

Observacao:

- Esta tabela substitui a parte principal de `coletores`.

### 3.4 Leituras e telemetria

#### `leituras_sensores`

Campos:

- `id`
- `sensor_id`
- `timestamp_utc`
- `valor`
- `qualidade`
- `origem`
- `created_at`

Relacionamentos:

- `sensor_id -> sensores.id`

Observacao:

- Esta tabela substitui `coletas`.

#### `medidores`

Campos:

- `id`
- `usina_id`
- `nome`
- `codigo`
- `tipo_medidor`
- `fabricante`
- `modelo`
- `demanda_contratada_kw`
- `status`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `grandezas_medidor.medidor_id -> medidores.id`
- `leituras_medidores.medidor_id -> medidores.id`

#### `grandezas_medidor`

Campos:

- `id`
- `medidor_id`
- `tipo_grandeza`
- `sensor_id`
- `created_at`

Relacionamentos:

- `medidor_id -> medidores.id`
- `sensor_id -> sensores.id`

Observacao:

- Esta tabela substitui a explosao de colunas como `pacp_id`, `pac_id`, `paip_id`, `pai_id`, `eap_id`, `ea_id` e semelhantes.

#### `leituras_medidores`

Campos:

- `id`
- `medidor_id`
- `timestamp_utc`
- `energia_ativa_kwh`
- `energia_reativa_kvarh`
- `potencia_ativa_kw`
- `potencia_reativa_kvar`
- `demanda_kw`
- `fator_potencia`
- `created_at`

Relacionamentos:

- `medidor_id -> medidores.id`

Observacao:

- Esta tabela substitui `leituras`.

### 3.5 Metricas e consolidados

#### `metricas`

Campos:

- `id`
- `usina_id`
- `instituicao_id`
- `nome`
- `codigo`
- `tipo_metrica`
- `unidade_medida`
- `origem`
- `formula`
- `status`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `instituicao_id -> instituicoes.id`
- `valores_metricas.metrica_id -> metricas.id`
- `eventos.metrica_id -> metricas.id`

Observacao:

- `instituicao_id` pode ser `NULL` quando a metrica for da usina inteira.
- Esta tabela substitui conceitualmente `coletores_virtuais`.

#### `valores_metricas`

Campos:

- `id`
- `metrica_id`
- `competencia_inicio`
- `competencia_fim`
- `granularidade`
- `cenario`
- `faixa_tarifaria`
- `bandeira_tarifaria`
- `clima`
- `valor`
- `valor_referencia`
- `created_at`

Relacionamentos:

- `metrica_id -> metricas.id`

Observacao:

- Esta tabela substitui `coletas_virtuais`.
- `granularidade` substitui ideias como `diario`, `mensal`, `anual` e `total`.
- `cenario` pode guardar valores como `realizado`, `projetado`, `meta`.
- `faixa_tarifaria` pode guardar valores como `hp`, `hfp`.
- `bandeira_tarifaria` pode guardar valores como `verde`, `amarela`, `vermelha`.
- `clima` deve ser apenas um campo descritivo simples, com valores como `ensolarado`, `nublado`, `chuvoso`, `dia`, `noite`.

### 3.6 Eventos e ocorrencias

#### `eventos`

Campos:

- `id`
- `usina_id`
- `sensor_id`
- `metrica_id`
- `nome`
- `tipo_evento`
- `condicao`
- `limite_min`
- `limite_max`
- `janela_minutos`
- `prioridade`
- `ativo`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `sensor_id -> sensores.id`
- `metrica_id -> metricas.id`
- `ocorrencias_eventos.evento_id -> eventos.id`

Observacao:

- `sensor_id` pode ser `NULL` quando o evento monitorar metrica.
- `metrica_id` pode ser `NULL` quando o evento monitorar leitura tecnica.

#### `ocorrencias_eventos`

Campos:

- `id`
- `evento_id`
- `timestamp_inicio`
- `timestamp_fim`
- `valor_observado`
- `valor_referencia`
- `status`
- `reconhecido_por_usuario_id`
- `descricao`
- `created_at`
- `updated_at`

Relacionamentos:

- `evento_id -> eventos.id`
- `reconhecido_por_usuario_id -> usuarios.id`
- `manutencoes.ocorrencia_evento_id -> ocorrencias_eventos.id`

Observacao:

- Esta tabela substitui a ideia de `alarmes`.

### 3.7 Manutencao

#### `tipos_manutencao`

Campos:

- `id`
- `nome`
- `status`

Relacionamentos:

- `manutencoes.tipo_manutencao_id -> tipos_manutencao.id`

#### `categorias_manutencao`

Campos:

- `id`
- `nome`
- `status`

Relacionamentos:

- `manutencoes.categoria_manutencao_id -> categorias_manutencao.id`

#### `causas_manutencao`

Campos:

- `id`
- `nome`
- `status`

Relacionamentos:

- `manutencoes.causa_manutencao_id -> causas_manutencao.id`

#### `acoes_manutencao`

Campos:

- `id`
- `nome`
- `status`

Relacionamentos:

- `manutencoes.acao_manutencao_id -> acoes_manutencao.id`

#### `unidades_medida`

Campos:

- `id`
- `nome`
- `sigla`

Relacionamentos:

- `custos_manutencao.unidade_id -> unidades_medida.id`

#### `tipos_anexo`

Campos:

- `id`
- `nome`
- `status`

Relacionamentos:

- `anexos_manutencao.tipo_anexo_id -> tipos_anexo.id`

#### `manutencoes`

Campos:

- `id`
- `usina_id`
- `ativo_id`
- `ocorrencia_evento_id`
- `tipo_manutencao_id`
- `categoria_manutencao_id`
- `causa_manutencao_id`
- `acao_manutencao_id`
- `titulo`
- `descricao`
- `responsavel_nome`
- `status`
- `data_inicio`
- `data_fim`
- `created_by_usuario_id`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `ativo_id -> ativos.id`
- `ocorrencia_evento_id -> ocorrencias_eventos.id`
- `tipo_manutencao_id -> tipos_manutencao.id`
- `categoria_manutencao_id -> categorias_manutencao.id`
- `causa_manutencao_id -> causas_manutencao.id`
- `acao_manutencao_id -> acoes_manutencao.id`
- `created_by_usuario_id -> usuarios.id`
- `custos_manutencao.manutencao_id -> manutencoes.id`
- `anexos_manutencao.manutencao_id -> manutencoes.id`

#### `custos_manutencao`

Campos:

- `id`
- `manutencao_id`
- `nome_item`
- `descricao_item`
- `quantidade`
- `unidade_id`
- `valor_unitario`
- `valor_total`
- `created_by_usuario_id`
- `created_at`

Relacionamentos:

- `manutencao_id -> manutencoes.id`
- `unidade_id -> unidades_medida.id`
- `created_by_usuario_id -> usuarios.id`

Observacao:

- Esta tabela substitui `valores_manutencoes`.

#### `anexos_manutencao`

Campos:

- `id`
- `manutencao_id`
- `tipo_anexo_id`
- `nome_arquivo`
- `url_arquivo`
- `uploaded_by_usuario_id`
- `created_at`

Relacionamentos:

- `manutencao_id -> manutencoes.id`
- `tipo_anexo_id -> tipos_anexo.id`
- `uploaded_by_usuario_id -> usuarios.id`

Observacao:

- Esta tabela substitui `anexos`.

### 3.8 Dashboards

#### `dashboards`

Campos:

- `id`
- `usina_id`
- `nome`
- `titulo`
- `descricao`
- `tipo_dashboard`
- `status`
- `created_at`
- `updated_at`

Relacionamentos:

- `usina_id -> usinas.id`
- `widgets.dashboard_id -> dashboards.id`

#### `widgets`

Campos:

- `id`
- `dashboard_id`
- `tipo_widget`
- `titulo`
- `ordem`
- `largura`
- `altura`
- `fonte_tipo`
- `fonte_id`
- `config_json`
- `imprime`
- `created_at`
- `updated_at`

Relacionamentos:

- `dashboard_id -> dashboards.id`

Observacao:

- `fonte_tipo` define se o widget le uma `metrica`, um `sensor`, um `medidor`, uma `ocorrencia_evento` ou outra fonte.
- `fonte_id` guarda o identificador do recurso apontado por `fonte_tipo`.

## 4. Substituicoes principais em relacao ao banco atual

| Banco atual | Modelo proposto |
|---|---|
| `locais_coletas` como centro de tudo | `usinas` |
| `coletores` | `sensores` |
| `coletas` | `leituras_sensores` |
| `coletores_virtuais` | `metricas` |
| `coletas_virtuais` | `valores_metricas` |
| `alarmes` | `ocorrencias_eventos` |
| `valores_manutencoes` | `custos_manutencao` |
| `anexos` | `anexos_manutencao` |
| colunas `pacp_id`, `pac_id`, `paip_id` etc. | `grandezas_medidor` |
| `usuarios_*_permissoes` | `permissoes_usuario` |

## 5. Regras de modelagem recomendadas

- usar `snake_case`;
- usar `created_at` e `updated_at` em vez de `created` e `modified`;
- usar `timestamp` em vez de `bigint` para tempo operacional novo;
- usar tabelas de dimensao em vez de dezenas de colunas por bandeira/faixa;
- manter `clima` como campo simples de contexto, e nao como tabela separada;
- evitar campos com erro de digitacao;
- evitar tabelas com mais de uma responsabilidade de negocio.

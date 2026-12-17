# ARA 1372 — Arquivo de Línguas Originárias

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1372 logo">

> Um fichário de gravações que guarda o consentimento com o mesmo cuidado que os arquivos.

**Dados fictícios de demo — rotulados, nunca apresentados como povos, línguas ou vocabulário reais.** Respeito primeiro: as comunidades originárias decidem o que é compartilhado, como e por quem. Busque sempre permissão, credite narradores/falantes como eles desejarem e honre o acesso restrito.

## O que faz

Audita metadados de preservação de registros de línguas originárias: checksums, cópias de segurança, consentimento e nível de acesso, sinalizando o que pede atenção primeiro.

## Recursos

- Nota de preservação por registro (checksum, cópias, consentimento, metadados completos)
- Sinais de risco: cópia única, sem checksum, consentimento não concedido, acesso restrito
- Ordenação por atenção primeiro e totais do arquivo (registros, nota média, minutos, em risco)
- Níveis de acesso são respeitados no relatório — restrito é um estado válido e protegido, não um problema a publicar
- Trilingual interface EN (default) / PT / ES with visible selector and saved preference; READMEs in the three languages.
- Local/private by design: `127.0.0.1:13720` only, Go standard library, zero dependencies.

## Demo (saída real, dados fictícios)

```console
$ ./bin/ara1372 demo
ARA 1372 — Indigenous Languages Archive (fictional demo, 2026-12-17)
- Celebration songs session (fictional example)         30/100  [missing_checksum single_copy consent_not_granted restricted_access]
- Trail place-names walk (fictional example)            40/100  [missing_checksum]
- Seed-keeping interview (fictional example)            55/100  [single_copy consent_not_granted restricted_access]
- Seasonal calendar notes (fictional example)           90/100  []
- River story recording (fictional example)            100/100  []
5 records · mean score 63.0 · 120 total minutes · 3 at risk · by access map[community:2 public:1 restricted:2] · warnings [fictional_data single_copy missing_checksum consent_not_granted restricted_access]
```

Interface (dashboard escuro premium, paleta/layout próprios):

![print](assets/print.png)

Gráfico gerado pelo próprio código (comando `grafico`, determinístico byte a byte):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1372 demo                      # offline demo (fictional, labelled)
./bin/ara1372 audit exemplo/registros.json   # main command on the example JSON
./bin/ara1372 grafico assets/grafico.svg
./bin/ara1372 serve                     # http://127.0.0.1:13720
./bin/ara1372 --version                 # ara1372 1.0.0
make check                             # tests + chart diff + demo + example
```

Só local — escuta em `127.0.0.1:13720`, sem rede externa, sem CDN, sem telemetria, zero dependências (só biblioteca padrão de Go).

## API local

- `GET /` — trilingual page (EN default, PT, ES; preference in localStorage)
- `GET /api/health` → `{"ok":true,"agente":"ara1372","porta":13720}`
- `GET /api/demo` — fictional demo result as JSON
- `POST /api/audit` — main command as JSON (same input as `exemplo/registros.json`)

## Testes

```bash
make check
```

Os testes cobrem o núcleo, a API/página local e a regra trilíngue (dicionários EN/PT/ES com chaves idênticas, seletor, preferência salva, READMEs linkados).

## Privacidade

Tudo roda na sua máquina. Nada é enviado para lugar nenhum; a única superfície de rede é a página local em `127.0.0.1:13720`.

## Limites honestos

Limites honestos: organizador local para registros e planos fornecidos por você. Não contém vocabulário, histórias ou fatos linguísticos originários reais, não verifica consentimento por você e não substitui a orientação da comunidade, falantes ou linguistas/arquivistas qualificados. Na dúvida, pergunte à comunidade — e aceite o “não”.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.

# ARA 1372 — Archivo de Lenguas Originarias

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1372 logo">

> Un fichero de grabaciones que guarda el consentimiento con el mismo cuidado que los archivos.

**Datos ficticios de demo — etiquetados, nunca presentados como pueblos, lenguas o vocabulario reales.** Respeto primero: las comunidades originarias deciden qué se comparte, cómo y por quién. Busca siempre permiso, acredita a narradores/hablantes como deseen y honra el acceso restringido.

## Qué hace

Audita metadatos de preservación de registros de lenguas originarias: checksums, copias de seguridad, consentimiento y nivel de acceso, señalando lo que necesita atención primero.

## Funciones

- Nota de preservación por registro (checksum, copias, consentimiento, metadatos completos)
- Señales de riesgo: copia única, sin checksum, consentimiento no concedido, acceso restringido
- Orden por atención primero y totales del archivo (registros, nota media, minutos, en riesgo)
- Los niveles de acceso se respetan en el informe — restringido es un estado válido y protegido, no un problema para publicar
- Trilingual interface EN (default) / PT / ES with visible selector and saved preference; READMEs in the three languages.
- Local/private by design: `127.0.0.1:13720` only, Go standard library, zero dependencies.

## Demo (salida real, datos ficticios)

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

Interfaz (panel oscuro premium, paleta/diseño propios):

![print](assets/print.png)

Gráfico generado por el propio código (comando `grafico`, determinista byte a byte):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1372 demo                      # offline demo (fictional, labelled)
./bin/ara1372 audit exemplo/registros.json   # main command on the example JSON
./bin/ara1372 grafico assets/grafico.svg
./bin/ara1372 serve                     # http://127.0.0.1:13720
./bin/ara1372 --version                 # ara1372 1.0.0
make check                             # tests + chart diff + demo + example
```

Solo local — escucha en `127.0.0.1:13720`, sin red externa, sin CDN, sin telemetría, cero dependencias (solo biblioteca estándar de Go).

## API local

- `GET /` — trilingual page (EN default, PT, ES; preference in localStorage)
- `GET /api/health` → `{"ok":true,"agente":"ara1372","porta":13720}`
- `GET /api/demo` — fictional demo result as JSON
- `POST /api/audit` — main command as JSON (same input as `exemplo/registros.json`)

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo, la API/página local y la regla trilingüe (diccionarios EN/PT/ES con claves idénticas, selector, preferencia guardada, READMEs enlazados).

## Privacidad

Todo se ejecuta en tu máquina. Nada se envía a ningún sitio; la única superficie de red es la página local en `127.0.0.1:13720`.

## Límites honestos

Límites honestos: organizador local para registros y planes que aportas. No contiene vocabulario, historias ni hechos lingüísticos originarios reales, no verifica el consentimiento por ti y no sustituye la guía de la comunidad, a los hablantes ni a lingüistas/archivistas calificados. Ante la duda, pregunta a la comunidad — y acepta el «no».

## Licencia

MIT — ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.

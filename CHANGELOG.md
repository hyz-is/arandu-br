# Changelog

Everything worth knowing about a release of Arandu BR is recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
the versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

A published module version is immutable: Go serves it from the proxy forever, so
a release is corrected by another release and never by moving a tag.

## [Unreleased]

## [0.10.0] - 2026-12-14

### Added

- `UF.Of`, the unit's name after its preposition: `br.UFAM.Of()` is
  "do Amazonas", `br.UFBA.Of()` "da Bahia", `br.UFSP.Of()` "de São Paulo".

## [0.9.0] - 2026-12-09

### Added

- `ibge.Municipality.Latitude` and `Longitude`: the seat of every one of the
  5,571 municipalities, in decimal degrees (SIRGAS 2000, four decimal places),
  read from the shapefile of IBGE's Localidades do Brasil 2022
  (`Localidades_Brasil_shp.zip`, published on 2025-11-19, read on 2026-12-09):
  the rows of category Cidade, and the state district of Fernando de Noronha.
- `ibge.Nearest(lat, lon)`, the municipality whose seat is closest to a point;
  `ibge.Near(lat, lon, n)`, the n closest; `ibge.Neighbors(code, n)`, the n
  seats closest to a municipality's own, in any unit; `ibge.DistanceKm` and
  `Municipality.DistanceKm`, the haversine distance in kilometres.
- `ibge.SeatSource`, the address the seats were read from.

### Changed

- `ibge/generate.go` also downloads the shapefile and reads its attribute
  table, and refuses a municipality without a seat, a seat outside Brazil or
  two seats of one municipality that disagree.

## [0.8.0] - 2026-12-09

### Added

- The `ibge` package (`github.com/hyz-is/arandu-br/ibge`): the 5,571
  municipalities and the 27 federative units of IBGE's public localities API,
  read on 2026-12-09 and compiled in from `ibge/localities.json`. A
  `Municipality` has the seven-digit `Code`, the `Name` as IBGE writes it, the
  `UF`, the `Slug` (`santa-barbara-doeste`, unique in its unit) and the
  `SlugUF` (`santa-barbara-doeste-sp`, unique in the country); a `State` has
  its two-digit code, its name and its `Region`.
- `ibge.ByCode`, `ibge.BySlug`, `ibge.Find` (a name in a unit, accents or
  not), `ibge.Lookup` (a name in every unit), `ibge.Search` (the suggestions of
  a city field), `ibge.Municipalities`, `ibge.MunicipalitiesIn`,
  `ibge.States`, `ibge.StateOf`, `ibge.Source` and `ibge.Retrieved`.
- `ibge.Slug`: a place name as an address, accents off, apostrophes dropped,
  everything else one hyphen. It wrote every stored slug.
- `ibge/generate.go`, which rewrites the list from the API (`go generate
  ./ibge`) and refuses a list whose units, codes or addresses do not agree.

## [0.7.0] - 2026-10-26

### Added

- The `telefone_ou_celular` rule (`RuleAnyPhone`), for a field with a dynamic
  mask that takes a mobile or a landline number, with or without the area code:
  `(11) 91234-5678`, `11912345678`, `91234-5678`, `(11) 3456-7890`, `34567890`.
  `celular_com_ddd` takes only a mobile number, and rules are joined by AND, so
  `celular_com_ddd|telefone_com_ddd` rejects everything.
- `ParseAnyPhone`, `ValidAnyPhone`, `NormalizePhone` and `FormatPhone`, which picks
  the mask by the number of digits.

## [0.6.0] - 2026-10-25

### Changed

- **Breaking:** `Rules()` is the `validation.Provider` an application hands to
  `Factory.Use` at boot, with Hesape `v0.88.0`: `validation.NewFactory(...).Use(br.Rules())`.
  It returned a slice of `Rule` before; the table is `Defs()` now, a slice of
  `validation.RuleDef`, and the `Rule` type is gone. `Install` stays as a
  deprecated wrapper around `Use(Rules())`.
- A rule that takes no argument no longer compiles with one, and
  `inscricao_estadual` needs exactly one of the 27 states.

## [0.5.0] - 2026-10-25

### Added

- Every rule of `geekcom/validator-docs` 3.12.0 and `laravellegends/pt-br-validator`
  13.0.0 under the names those packages use in a rule string, with the
  alphanumeric CNPJ the Receita Federal issues (check digits over ASCII minus
  48) beside the numeric one, and CPF and CNPJ always handled as text. The
  rules, with their aliases:
  `cpf`, `cnpj`, `cpf_ou_cnpj`, `cpf_or_cnpj`, `cpf_cnpj`, `formato_cpf`,
  `formato_cnpj`, `formato_cpf_ou_cnpj`, `formato_cpf_cnpj`, `cep`,
  `formato_cep`, `celular`, `celular_com_ddd`, `celular_com_codigo`,
  `celular_com_codigo_sem_mascara`, `telefone`, `telefone_com_ddd`,
  `telefone_com_codigo`, `ddd`, `placa`, `formato_placa_de_veiculo`,
  `renavam`, `cnh`, `titulo_eleitor`, `nis`, `pis`, `formato_nis`,
  `formato_pis`, `cns`, `certidao`, `formato_certidao`, `uf`, `passaporte`,
  `inscricao_estadual`, `data`, `horario`, `brl`, `moeda`.
- The constants naming them: `RuleCPF`, `RuleCNPJ`, `RuleCPFOrCNPJ`, `RuleCEP`, `RuleMobile`, `RuleBRL`, `RuleLocalMobile`, `RuleMobileWithCountry`, `RuleMobileWithCountryBare`, `RuleLocalLandline`, `RuleLandline`, `RuleLandlineWithCountry`, `RuleAreaCode`, `RuleCPFFormat`, `RuleCNPJFormat`, `RuleCPFOrCNPJFormat`, `RuleCEPFormat`, `RulePlate`, `RulePlateFormat`, `RuleRenavam`, `RuleCNH`, `RuleVoterTitle`, `RuleNIS`, `RulePIS`, `RuleNISFormat`, `RulePISFormat`, `RuleCNS`, `RuleCivilCertificate`, `RuleCivilCertificateFormat`, `RuleUF`, `RulePassport`, `RuleStateRegistration`, `RuleDate`, `RuleTimeOfDay`, `RuleMoney`.
- `Rules()`, `Install` and `Messages`: one registration value that an
  application installs on its validation factory at boot, with the pt-BR
  message of each rule and the `:uf` replacer of `inscricao_estadual`.
- `ParseDate`, `ParseTimeOfDay`, `NormalizeCPF`, `NormalizeCNPJ` and a parser,
  validator and error for each document.

### Changed

- **Breaking:** the `celular` rule is a mobile number without the area code, as
  in `laravellegends/pt-br-validator`; what it used to check is `celular_com_ddd`.
  `RuleMobile` now holds `celular_com_ddd`, so code that uses the constant
  keeps checking the same thing. `RuleCPFOrCNPJ` holds `cpf_ou_cnpj`;
  `cpf_or_cnpj` stays as an alias.
- The default messages are Brazilian Portuguese and carry `:attribute`; they were
  English without the attribute.
- Registration in `init()` is deprecated: it still registers the names of
  v0.4.1, and the new names exist only after `Install`.
- Requires Go `1.26.10`, the release that fixes the standard library
  vulnerabilities a module built on the Arandu kernel reaches, and Hesape
  `v0.85.0`.

## [0.4.1] - 2026-10-19

### Fixed

- `ParseMobile`, `ValidMobile` and the `celular` rule accept a mobile number
  punctuated without the space after the area code, `(00)00000-0000`, the way
  it is often typed; it returns the same eleven digits.

## [0.4.0] - 2026-10-19

### Added

- `BRLFormat.WithoutSymbol`: `FormatBRL` without the `R$` and the space after
  it, `1.234,56`, the way a form field is filled with an amount; with
  `WithoutGrouping`, `1234,56`. `ParseBRL` reads both back.
- `BRLDecimal`: an exact amount of reais held as decimal text, `1234.5678`,
  written with the symbol, the grouping and the comma and every digit of the
  fraction kept, `R$ 1.234,5678`. A value that is not a decimal is returned
  unchanged.
- `DateTime`: a day and a time of day, `31/12/2026 15:04`, in the location the
  time holds.

## [0.3.0] - 2026-10-15

### Added

- `RedactCPF` and `RedactCNPJ`: a CPF or a CNPJ written with part of it
  hidden, through a `Redaction` spelled like the document -- `#` shows a
  position, every other character is written as it stands -- in the
  punctuated or the bare length. A value of another shape, or a redaction of
  neither length, gives `""`, never the value itself; the check digits are
  not checked.
- The `Redaction` type and five named ones: `KeepCPFMiddle`
  (`***.456.789-**`), `KeepCPFMiddleBare` (`***456789**`),
  `KeepCPFCheckDigits` (`***.***.***-00`), `KeepCPFLastFive`
  (`***.***.789-00`) and `KeepCNPJEnds` (`12.***.***/****-35`).
- `ParseBRL` and `ValidBRL`: an amount in reais as a person types it --
  `R$ 1.234,56`, `1234,56`, `1.500`, `R$ 47`, whitespace around it -- or as an
  HTML number input submits it, `1234.56`; returned as centavos in an `int64`.
  A sign, a misplaced dot or space, a third decimal and an overflow are
  refused.
- `ErrInvalidBRL`.
- The `hesape/validation` rule `brl`, named by `RuleBRL`, registered with the
  other five when the package is initialized.
- `FormatBRL` and `BRLFormat`: `BRL` without the grouping (`R$ 1234,56`,
  `WithoutGrouping`) or without the centavos of a whole amount (`R$ 47`,
  `WithoutZeroCents`). `BRL` is `FormatBRL` with the zero `BRLFormat`, and
  writes what it wrote before.

## [0.2.0] - 2026-10-11

### Added

- `ParseMobile`, `ValidMobile` and `Mobile`: a Brazilian mobile number written
  bare or as `(00) 00000-0000`, with an area code Anatel assigns, the leading
  `9`, and the nine followed by eight zeros refused; returned as its eleven
  digits, and punctuated for a page.
- `ErrInvalidMobile`.
- The `hesape/validation` rule `celular`, named by `RuleMobile`, registered
  with the other four when the package is initialized.

## [0.1.2] - 2026-10-09

### Changed

- Requires Hesape v0.54.0. The manifest's framework floor is `>= 0.56`:
  Framework v0.56.0 is the first release built on that Hesape. No symbol,
  rule name, accepted value or returned spelling changes; `apidiff` against
  v0.1.1 reports nothing, and `hesape/validation` and `hesape/enum`, the two
  packages this one imports, did not change between Hesape v0.52.0 and
  v0.54.0.
- An application below those releases upgrades them first, following their
  upgrade guides from the versions it required before. Framework v0.56.0
  removed `config.Config.SessionTTL` and stopped reading `SESSION_TTL` in
  `config.Load`; an application that boots with `bootstrap.LoadConfiguration`
  compiles and boots unchanged.

## [0.1.1] - 2026-10-09

### Changed

- Requires Hesape v0.52.0. The manifest's framework floor is `>= 0.55`:
  Framework v0.55.1 is the first release built on that Hesape. No symbol,
  rule name, accepted value or returned spelling changes; `apidiff` against
  v0.1.0 reports nothing.
- An application below those releases upgrades them first, following their
  upgrade guides from the versions it required before. Hesape v0.52.0 removed
  the names it had deprecated; from Framework v0.55.0 an unread `SESSION_*`
  setting stops the boot, and from v0.54.0 a boolean setting that does not
  read as one does.

## [0.1.0] - 2026-10-09

### Added

- `ParseCPF`, `ValidCPF`, `CPFCheckDigits` and `CPF`: a CPF written bare or as
  `000.000.000-00`, checked against its two check digits, the repetitions of
  one digit refused, returned bare; and punctuated for a page.
- `ParseCNPJ`, `ValidCNPJ`, `CNPJCheckDigits` and `CNPJ`: the alphanumeric
  CNPJ, of which the numeric one is the all-digit case, written bare or as
  `00.000.000/0000-00`, a lower-case letter read as its capital.
- `ParseCEP`, `ValidCEP` and `CEP`: eight digits, bare or as `00000-000`, and
  not below `01000-000`.
- `ErrInvalidCPF`, `ErrInvalidCNPJ`, `ErrInvalidCEP` and `ErrInvalidUF`.
- The `hesape/validation` rules `cpf`, `cnpj`, `cpf_or_cnpj` and `cep`,
  registered when the package is initialized and named by `RuleCPF`,
  `RuleCNPJ`, `RuleCPFOrCNPJ` and `RuleCEP`. Each takes no argument and only a
  string, and leaves a blank value to `required` or `nullable`.
- `BRL`: centavos as `R$ 1.234,56`, the sign before the symbol, for every
  `int64`, reading no process-wide setting.
- `Date`: the day a `time.Time` holds in its own location, as `dd/mm/yyyy`.
- `UF`, the twenty-seven federative units: `UFValues`, `Valid`, `String`,
  `Label`, `ParseUF`, and `Value` and `Scan` for a column. It satisfies
  `enum.Enum`.
- `arandu.mod.toml` as `hyz-is/br`, declaring no capability and
  `framework = ">= 0.51"`; the module requires Hesape `v0.50.1` and nothing
  else.
- The `br-package` skill, marked `audience: app`, for an application that
  installs the package.

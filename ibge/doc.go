// Package ibge is the list of the Brazilian municipalities and federative
// units as IBGE publishes it: the seven-digit code, the name, the unit, and the
// name as an address.
//
// The list is data compiled into the package from localities.json, which
// generate.go writes from IBGE's public localities API; Source and Retrieved
// say where and when it was read. Nothing is fetched at run time, so the
// package makes no call and reads no file, and an application that does not
// import it does not carry the list.
//
//	m, ok := ibge.ByCode("3552205")              // Sorocaba, SP
//	m, ok := ibge.BySlug("sorocaba-sp")          // the address of a city page
//	m, ok := ibge.Find(br.UFSP, "Embu Guacu")    // Embu-Guaçu, by its name without the accent
//	list := ibge.Search("sao jose", 10)          // a city field's suggestions
//	list := ibge.MunicipalitiesIn(br.UFSP)       // the 645 of São Paulo
//
// Slug is the one function every lookup by name goes through, and the one that
// wrote the stored slugs: accents off, apostrophes dropped, everything else
// that is not a letter or a digit one hyphen. A municipality's Slug is unique
// in its unit; its SlugUF, the slug and the unit, is unique in the country.
//
// The list changes when a municipality is created or renamed, which is rare
// and is a new release of this package: run go generate ./ibge, read the diff,
// and say what changed in the changelog.
package ibge

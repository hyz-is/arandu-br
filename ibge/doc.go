// Package ibge is the list of the Brazilian municipalities and federative
// units as IBGE publishes it: the seven-digit code, the name, the unit, the
// name as an address, and the latitude and longitude of the seat.
//
// The list is data compiled into the package from localities.json, which
// generate.go writes from IBGE's public localities API and, for the seats,
// from IBGE's Localidades do Brasil 2022; Source, SeatSource and Retrieved say
// where and when it was read. Nothing is fetched at run time, so the
// package makes no call and reads no file, and an application that does not
// import it does not carry the list.
//
//	m, ok := ibge.ByCode("3552205")              // Sorocaba, SP
//	m, ok := ibge.BySlug("sorocaba-sp")          // the address of a city page
//	m, ok := ibge.Find(br.UFSP, "Embu Guacu")    // Embu-Guaçu, by its name without the accent
//	list := ibge.Search("sao jose", 10)          // a city field's suggestions
//	list := ibge.MunicipalitiesIn(br.UFSP)       // the 645 of São Paulo
//	m, ok := ibge.Nearest(-23.4780, -47.4900)    // the seat nearest to a visitor: Sorocaba
//	list := ibge.Neighbors("3552205", 8)         // the eight seats nearest to Sorocaba's
//	km := ibge.DistanceKm(lat1, lon1, lat2, lon2) // the straight line between two points
//
// Slug is the one function every lookup by name goes through, and the one that
// wrote the stored slugs: accents off, apostrophes dropped, everything else
// that is not a letter or a digit one hyphen. A municipality's Slug is unique
// in its unit; its SlugUF, the slug and the unit, is unique in the country.
//
// Nearest, Near and Neighbors measure to the seats, by the haversine formula
// on a sphere of the Earth's mean radius, and scan the whole list: about fifty
// microseconds a call, with nothing to build or keep.
//
// The list changes when a municipality is created or renamed, which is rare
// and is a new release of this package: run go generate ./ibge, read the diff,
// and say what changed in the changelog.
package ibge

// Package mapsrc reads a map as cod2map does, from its .map file and those of
// the prefabs it places, with no Radiant running, and checks it for what stops
// a compile (Check).
//
// Walk hands out every entity, brush and patch where it stands in the map: a
// prefab's turned by its angles and moved to its origin, prefabs in prefabs
// included. What sits on a layer the map flags ignore (a stock map's "DO NOT
// COMPILE") is left out, prefabs too. These rules, and Placed.Key's, are read
// off the entities of Treyarch's zm_giant.d3dbsp against its .map files.
//
// Check answers what cod2map's own message leaves out: "Winding point limit
// (64) exceeded on brush face" names no brush, and MAX_MAP_PLANES no prefab.
// It is asked for, never run before a build: cod2map's verdict is the one that
// counts, and TestStockMapsAreClean holds the rules to what Treyarch's own
// maps do.
package mapsrc

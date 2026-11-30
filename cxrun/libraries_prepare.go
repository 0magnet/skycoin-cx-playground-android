package cxrun

import (
	constants "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
	cxast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	compileropcodes "github.com/skycoin/skycoin-cx/t4-cx-library-compileropcodes"
	cxiropcodes "github.com/skycoin/skycoin-cx/t4-cx-library-cxiropcodes"
	metaopcodes "github.com/skycoin/skycoin-cx/t4-cx-library-metaopcodes"
	reflectopcodes "github.com/skycoin/skycoin-cx/t4-cx-library-reflectopcodes"
	serializeopcodes "github.com/skycoin/skycoin-cx/t4-cx-library-serializeopcodes"
	core "github.com/skycoin/skycoin-cx/t5-cx-runtime-core"
)

// librariesPrepareOld makes the room of the reflect, serialize, meta, cxir
// and compiler libraries for a run on the old loop, as skycoin-cx
// core.ExecutorRun does before interpreter.RunCompiled.
func librariesPrepareOld(prgrm *cxast.CXProgram) {
	active := core.LibrariesActive(prgrm)
	compilerActive := active[constants.LibraryNumberCompiler]
	reflectopcodes.LibraryPrepare(prgrm)
	serializeopcodes.LibraryPrepare(reflectopcodes.Library.LibraryTypeTable)
	metaopcodes.LibraryPrepare(reflectopcodes.Library.LibraryTypeTable)
	if !active[constants.LibraryNumberCxir] && !compilerActive {
		return
	}
	prgrm.CxIrState.CxIrStateManagerGrowBoundary()
	prgrm.CxIrState.StringPool.StringPoolFreeze()
	var current *ir.Image
	if image, _, outside := core.ExecutorLower(prgrm); outside == "" {
		current = &image
	}
	cxiropcodes.LibraryPrepare(current, &prgrm.ProgramOperationsEnabled)
	if compilerActive {
		compileropcodes.LibraryCompilerSet(compilerBinding{})
		compileropcodes.LibraryPrepare(&prgrm.ProgramOperationsEnabled, prgrm.ProgramOutputMode, reflectopcodes.Library.LibraryTypeTable.ReflectTableBytes, cxiropcodes.Library.LibraryImageStore)
	}
}

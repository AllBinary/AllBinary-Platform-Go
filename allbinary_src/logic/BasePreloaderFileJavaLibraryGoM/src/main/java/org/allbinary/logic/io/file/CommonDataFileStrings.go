/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2026 AllBinary 
 *  
 * By agreeing to this license you and any business entity you represent are 
 * legally bound to the AllBinary Open License Version 1 legal agreement. 
 *  
 * You may obtain the AllBinary Open License Version 1 legal agreement from 
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
 *  
 * Created By: Travis Berthelot 
 *   
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type CommonDataFileStrings struct {
    XML string
    _XML string
    JSON string
    _JSON string
    XSL string
    _XSL string
    JAVA string
    _JAVA string
    KT string
    _KT string
    TS string
    _TS string
    JS string
    _JS string
    CPP string
    _CPP string
    H string
    _H string
    PY string
    _PY string
    GO string
    _GO string
    CS string
    _CS string
    ADB string
    _ADB string
    ADS string
    _ADS string
    ADA string
    _ADA string
    RUST string
    _RUST string
    C string
    _C string
    CSHARP string
    _CSHARP string
    ERL string
    _ERL string
    HS string
    _HS string
    HX string
    _HX string
    LUA string
    _LUA string
    PAS string
    _PAS string
    ML string
    _ML string
    PL string
    _PL string
    RB string
    _RB string
    ZIG string
    _ZIG string
    PM string
    _PM string
    KTS string
    _KTS string
    CBL string
    _CBL string
    COB string
    _COB string
    F90 string
    _F90 string
    F string
    _F string
    DART string
    _DART string
    EX string
    _EX string
    EXS string
    _EXS string
    M string
    _M string
    SWIFT string
    _SWIFT string
    ASM string
    _ASM string
    S string
    _S string
    NIM string
    _NIM string
    VALA string
    _VALA string
    LISP string
    _LISP string
    RKT string
    _RKT string
    SCM string
    _SCM string
    AS string
    _AS string
    OBX string
    _OBX string
    SCALA string
    _SCALA string
    GROOVY string
    _GROOVY string
    JL string
    _JL string
    TCL string
    _TCL string
    WREN string
    _WREN string
    JANET string
    _JANET string
    GR string
    _GR string
    ELM string
    _ELM string
    KOTLIN string
    TYPESCRIPT string
    JAVASCRIPT string
    C_PLUS_PLUS string
    PYTHON string
    C_SHARP string
    RUST_NAME string
    RUBY string
    PERL string
    OBJECT_PASCAL string
    OCAML string
    HASKELL string
    HAXE string
    ERLANG string
    COBOL string
    FORTRAN string
    ELIXIR string
    OBJECTIVE_C string
    RACKET string
    SCHEME string
    ACTIONSCRIPT string
    OBERON_PLUS string
    JULIA string
    GRAIN string
    CPLUSPLUS string
    GOLANG string
    CSHARP_ALIAS string
    C23 string
    PASCAL string
    OBJECT_PASCAL_ALIAS string
    OBJC string
    OBJECTIVE_C_ALIAS string
    ASSEMBLY string
    COMMON_LISP string
    OBERON string
    OBERON_PLUS_ALIAS string
    KT_SHORT_NAME string
    TS_SHORT_NAME string
    JS_SHORT_NAME string
    CPP_SHORT_NAME string
    PY_SHORT_NAME string
    GO_SHORT_NAME string
    CS_SHORT_NAME string
    ADA_SHORT_NAME string
    RUST_SHORT_NAME string
    LUA_SHORT_NAME string
    C_SHORT_NAME string
    ZIG_SHORT_NAME string
    RB_SHORT_NAME string
    PL_SHORT_NAME string
    PAS_SHORT_NAME string
    ML_SHORT_NAME string
    HS_SHORT_NAME string
    HX_SHORT_NAME string
    ERL_SHORT_NAME string
    CBL_SHORT_NAME string
    F90_SHORT_NAME string
    DART_SHORT_NAME string
    EX_SHORT_NAME string
    OBJC_SHORT_NAME string
    SWIFT_SHORT_NAME string
    ASM_SHORT_NAME string
    NIM_SHORT_NAME string
    VALA_SHORT_NAME string
    LISP_SHORT_NAME string
    RKT_SHORT_NAME string
    SCM_SHORT_NAME string
    AS_SHORT_NAME string
    OBX_SHORT_NAME string
    SCALA_SHORT_NAME string
    GROOVY_SHORT_NAME string
    JL_SHORT_NAME string
    TCL_SHORT_NAME string
    WREN_SHORT_NAME string
    JANET_SHORT_NAME string
    GR_SHORT_NAME string
    ELM_SHORT_NAME string
    UNCRYPTED_EXTENSION string
    ENCRYPTED_EXTENSION string
}

var CommonDataFileStrings_Instance *CommonDataFileStrings 

func (this *CommonDataFileStrings) initFields() {
    this.XML = "xml"
    this._XML = ".xml"
    this.JSON = "json"
    this._JSON = ".json"
    this.XSL = "xsl"
    this._XSL = ".xsl"
    this.JAVA = "java"
    this._JAVA = ".java"
    this.KT = "kt"
    this._KT = ".kt"
    this.TS = "ts"
    this._TS = ".ts"
    this.JS = "js"
    this._JS = ".js"
    this.CPP = "cpp"
    this._CPP = ".cpp"
    this.H = "h"
    this._H = ".h"
    this.PY = "py"
    this._PY = ".py"
    this.GO = "go"
    this._GO = ".go"
    this.CS = "cs"
    this._CS = ".cs"
    this.ADB = "adb"
    this._ADB = ".adb"
    this.ADS = "ads"
    this._ADS = ".ads"
    this.ADA = "ada"
    this._ADA = ".ada"
    this.RUST = "rs"
    this._RUST = ".rs"
    this.C = "c"
    this._C = ".c"
    this.CSHARP = "cs"
    this._CSHARP = ".cs"
    this.ERL = "erl"
    this._ERL = ".erl"
    this.HS = "hs"
    this._HS = ".hs"
    this.HX = "hx"
    this._HX = ".hx"
    this.LUA = "lua"
    this._LUA = ".lua"
    this.PAS = "pas"
    this._PAS = ".pas"
    this.ML = "ml"
    this._ML = ".ml"
    this.PL = "pl"
    this._PL = ".pl"
    this.RB = "rb"
    this._RB = ".rb"
    this.ZIG = "zig"
    this._ZIG = ".zig"
    this.PM = "pm"
    this._PM = ".pm"
    this.KTS = "kts"
    this._KTS = ".kts"
    this.CBL = "cbl"
    this._CBL = ".cbl"
    this.COB = "cob"
    this._COB = ".cob"
    this.F90 = "f90"
    this._F90 = ".f90"
    this.F = "f"
    this._F = ".f"
    this.DART = "dart"
    this._DART = ".dart"
    this.EX = "ex"
    this._EX = ".ex"
    this.EXS = "exs"
    this._EXS = ".exs"
    this.M = "m"
    this._M = ".m"
    this.SWIFT = "swift"
    this._SWIFT = ".swift"
    this.ASM = "asm"
    this._ASM = ".asm"
    this.S = "s"
    this._S = ".s"
    this.NIM = "nim"
    this._NIM = ".nim"
    this.VALA = "vala"
    this._VALA = ".vala"
    this.LISP = "lisp"
    this._LISP = ".lisp"
    this.RKT = "rkt"
    this._RKT = ".rkt"
    this.SCM = "scm"
    this._SCM = ".scm"
    this.AS = "as"
    this._AS = ".as"
    this.OBX = "obx"
    this._OBX = ".obx"
    this.SCALA = "scala"
    this._SCALA = ".scala"
    this.GROOVY = "groovy"
    this._GROOVY = ".groovy"
    this.JL = "jl"
    this._JL = ".jl"
    this.TCL = "tcl"
    this._TCL = ".tcl"
    this.WREN = "wren"
    this._WREN = ".wren"
    this.JANET = "janet"
    this._JANET = ".janet"
    this.GR = "gr"
    this._GR = ".gr"
    this.ELM = "elm"
    this._ELM = ".elm"
    this.KOTLIN = "kotlin"
    this.TYPESCRIPT = "typescript"
    this.JAVASCRIPT = "javascript"
    this.C_PLUS_PLUS = "c++"
    this.PYTHON = "python"
    this.C_SHARP = "c#"
    this.RUST_NAME = "rust"
    this.RUBY = "ruby"
    this.PERL = "perl"
    this.OBJECT_PASCAL = "objectpascal"
    this.OCAML = "ocaml"
    this.HASKELL = "haskell"
    this.HAXE = "haxe"
    this.ERLANG = "erlang"
    this.COBOL = "cobol"
    this.FORTRAN = "fortran"
    this.ELIXIR = "elixir"
    this.OBJECTIVE_C = "objective-c"
    this.RACKET = "racket"
    this.SCHEME = "scheme"
    this.ACTIONSCRIPT = "actionscript"
    this.OBERON_PLUS = "oberon+"
    this.JULIA = "julia"
    this.GRAIN = "grain"
    this.CPLUSPLUS = "cplusplus"
    this.GOLANG = "golang"
    this.CSHARP_ALIAS = "csharp"
    this.C23 = "c23"
    this.PASCAL = "pascal"
    this.OBJECT_PASCAL_ALIAS = "object pascal"
    this.OBJC = "objc"
    this.OBJECTIVE_C_ALIAS = "objectivec"
    this.ASSEMBLY = "assembly"
    this.COMMON_LISP = "common lisp"
    this.OBERON = "oberon"
    this.OBERON_PLUS_ALIAS = "oberonplus"
    this.KT_SHORT_NAME = "Kt"
    this.TS_SHORT_NAME = "Ts"
    this.JS_SHORT_NAME = "Js"
    this.CPP_SHORT_NAME = "Cpp"
    this.PY_SHORT_NAME = "Py"
    this.GO_SHORT_NAME = "Go"
    this.CS_SHORT_NAME = "Cs"
    this.ADA_SHORT_NAME = "Ada"
    this.RUST_SHORT_NAME = "Rust"
    this.LUA_SHORT_NAME = "Lua"
    this.C_SHORT_NAME = "C"
    this.ZIG_SHORT_NAME = "Zig"
    this.RB_SHORT_NAME = "Rb"
    this.PL_SHORT_NAME = "Pl"
    this.PAS_SHORT_NAME = "Pas"
    this.ML_SHORT_NAME = "Ml"
    this.HS_SHORT_NAME = "Hs"
    this.HX_SHORT_NAME = "Hx"
    this.ERL_SHORT_NAME = "Erl"
    this.CBL_SHORT_NAME = "Cbl"
    this.F90_SHORT_NAME = "F90"
    this.DART_SHORT_NAME = "Dart"
    this.EX_SHORT_NAME = "Ex"
    this.OBJC_SHORT_NAME = "ObjC"
    this.SWIFT_SHORT_NAME = "Swift"
    this.ASM_SHORT_NAME = "Asm"
    this.NIM_SHORT_NAME = "Nim"
    this.VALA_SHORT_NAME = "Vala"
    this.LISP_SHORT_NAME = "Lisp"
    this.RKT_SHORT_NAME = "Rkt"
    this.SCM_SHORT_NAME = "Scm"
    this.AS_SHORT_NAME = "As"
    this.OBX_SHORT_NAME = "Obx"
    this.SCALA_SHORT_NAME = "Scala"
    this.GROOVY_SHORT_NAME = "Groovy"
    this.JL_SHORT_NAME = "Jl"
    this.TCL_SHORT_NAME = "Tcl"
    this.WREN_SHORT_NAME = "Wren"
    this.JANET_SHORT_NAME = "Janet"
    this.GR_SHORT_NAME = "Gr"
    this.ELM_SHORT_NAME = "Elm"
    this.UNCRYPTED_EXTENSION = this.XML
    this.ENCRYPTED_EXTENSION = "abd"
}

func NewCommonDataFileStrings() *CommonDataFileStrings {
javaObject := new(CommonDataFileStrings)
 return JavaInit_NewCommonDataFileStrings(javaObject, javaObject) }
func JavaInit_NewCommonDataFileStrings(this *CommonDataFileStrings, javaSelf any) *CommonDataFileStrings {
CommonDataFileStrings_EnsureInitialized()

    
    this.initFields()
    return this
}


func CommonDataFileStrings_GetInstance() *CommonDataFileStrings {
CommonDataFileStrings_EnsureInitialized()

        return (*CommonDataFileStrings_Instance_Access())
}


var CommonDataFileStrings_classInit JavaClassInit
func CommonDataFileStrings_EnsureInitialized() {
CommonDataFileStrings_classInit.Ensure(func() {
CommonDataFileStrings_Instance = NewCommonDataFileStrings()
})
}
func CommonDataFileStrings_Instance_Access() **CommonDataFileStrings { CommonDataFileStrings_EnsureInitialized(); return &CommonDataFileStrings_Instance }

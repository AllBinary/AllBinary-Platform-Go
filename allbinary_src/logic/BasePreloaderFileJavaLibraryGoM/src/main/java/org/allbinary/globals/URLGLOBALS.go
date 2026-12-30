/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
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

type URLGLOBALS struct {
}

var URLGLOBALS_UrlGlobalsInterface IUrlGlobalsInterface 

func NewURLGLOBALS() *URLGLOBALS {
javaObject := new(URLGLOBALS)
 return JavaInit_NewURLGLOBALS(javaObject, javaObject) }
func JavaInit_NewURLGLOBALS(this *URLGLOBALS, javaSelf any) *URLGLOBALS {
URLGLOBALS_EnsureInitialized()

    
    return this
}


func URLGLOBALS_Init(urlGlobalsInterface IUrlGlobalsInterface) {
urlGlobalsInterface = JavaDesktopDynamic(urlGlobalsInterface)

URLGLOBALS_EnsureInitialized()

        (*URLGLOBALS_UrlGlobalsInterface_Access()) = urlGlobalsInterface
}


func URLGLOBALS_IsTestingMode() bool {
URLGLOBALS_EnsureInitialized()

        return (*URLGLOBALS_UrlGlobalsInterface_Access()).IsTestingMode()
}


func URLGLOBALS_GetWebappPath() string {
URLGLOBALS_EnsureInitialized()

        return (*URLGLOBALS_UrlGlobalsInterface_Access()).GetWebappPath()
}


func URLGLOBALS_GetTestHtmlPath() string {
URLGLOBALS_EnsureInitialized()

        return (*URLGLOBALS_UrlGlobalsInterface_Access()).GetTestHtmlPath()
}


// throws Exception
func URLGLOBALS_GetMainPath() string {
URLGLOBALS_EnsureInitialized()

        return (*URLGLOBALS_UrlGlobalsInterface_Access()).GetMainPath()
}


var URLGLOBALS_classInit JavaClassInit
func URLGLOBALS_EnsureInitialized() {
URLGLOBALS_classInit.Ensure(func() {
URLGLOBALS_UrlGlobalsInterface = (*AppUrlGlobals_NULL_APP_URL_GLOBALS_Access())
})
}
func URLGLOBALS_UrlGlobalsInterface_Access() *IUrlGlobalsInterface { URLGLOBALS_EnsureInitialized(); return &URLGLOBALS_UrlGlobalsInterface }

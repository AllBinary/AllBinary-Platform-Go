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

type LicenseLoadingTypeFactory struct {
    INITIAL_LOADING *LicenseLoadingType
    GAME_START *LicenseLoadingType
    LOGIN *LicenseLoadingType
    OTHER *LicenseLoadingType
}

var LicenseLoadingTypeFactory_Instance *LicenseLoadingTypeFactory 

func (this *LicenseLoadingTypeFactory) initFields() {
    this.INITIAL_LOADING = NewLicenseLoadingType("Initial Loading")
    this.GAME_START = NewLicenseLoadingType("Game Start")
    this.LOGIN = NewLicenseLoadingType("Login")
    this.OTHER = NewLicenseLoadingType("Other/Usually The First Non Demo Level")
}

func NewLicenseLoadingTypeFactory() *LicenseLoadingTypeFactory {
javaObject := new(LicenseLoadingTypeFactory)
 return JavaInit_NewLicenseLoadingTypeFactory(javaObject, javaObject) }
func JavaInit_NewLicenseLoadingTypeFactory(this *LicenseLoadingTypeFactory, javaSelf any) *LicenseLoadingTypeFactory {
LicenseLoadingTypeFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func LicenseLoadingTypeFactory_GetIntance() *LicenseLoadingTypeFactory {
LicenseLoadingTypeFactory_EnsureInitialized()

        return (*LicenseLoadingTypeFactory_Instance_Access())
}

var LicenseLoadingTypeFactory_classInit JavaClassInit
func LicenseLoadingTypeFactory_EnsureInitialized() {
LicenseLoadingTypeFactory_classInit.Ensure(func() {
LicenseLoadingTypeFactory_Instance = NewLicenseLoadingTypeFactory()
})
}
func LicenseLoadingTypeFactory_Instance_Access() **LicenseLoadingTypeFactory { LicenseLoadingTypeFactory_EnsureInitialized(); return &LicenseLoadingTypeFactory_Instance }

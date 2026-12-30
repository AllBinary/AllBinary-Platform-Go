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

type LicenseStrings struct {
    LOCKED string
}

var LicenseStrings_Instance *LicenseStrings 

func (this *LicenseStrings) initFields() {
    this.LOCKED = "Demo Locked Feature"
}

func NewLicenseStrings() *LicenseStrings {
javaObject := new(LicenseStrings)
 return JavaInit_NewLicenseStrings(javaObject, javaObject) }
func JavaInit_NewLicenseStrings(this *LicenseStrings, javaSelf any) *LicenseStrings {
LicenseStrings_EnsureInitialized()

    
    this.initFields()
    return this
}


func LicenseStrings_GetInstance() *LicenseStrings {
LicenseStrings_EnsureInitialized()

        return (*LicenseStrings_Instance_Access())
}

var LicenseStrings_classInit JavaClassInit
func LicenseStrings_EnsureInitialized() {
LicenseStrings_classInit.Ensure(func() {
LicenseStrings_Instance = NewLicenseStrings()
})
}
func LicenseStrings_Instance_Access() **LicenseStrings { LicenseStrings_EnsureInitialized(); return &LicenseStrings_Instance }

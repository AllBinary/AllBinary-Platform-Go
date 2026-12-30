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

type AndroidInfoFactory struct {
    Version int
}

var AndroidInfoFactory_Instance *AndroidInfoFactory 

func (this *AndroidInfoFactory) initFields() {
    this.Version = 8
}

func NewAndroidInfoFactory() *AndroidInfoFactory {
javaObject := new(AndroidInfoFactory)
 return JavaInit_NewAndroidInfoFactory(javaObject, javaObject) }
func JavaInit_NewAndroidInfoFactory(this *AndroidInfoFactory, javaSelf any) *AndroidInfoFactory {
AndroidInfoFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func AndroidInfoFactory_GetInstance() *AndroidInfoFactory {
AndroidInfoFactory_EnsureInitialized()

        return (*AndroidInfoFactory_Instance_Access())
}


func (this *AndroidInfoFactory) GetVersion() int {
        return this.Version
}


var AndroidInfoFactory_classInit JavaClassInit
func AndroidInfoFactory_EnsureInitialized() {
AndroidInfoFactory_classInit.Ensure(func() {
AndroidInfoFactory_Instance = NewAndroidInfoFactory()
})
}
func AndroidInfoFactory_Instance_Access() **AndroidInfoFactory { AndroidInfoFactory_EnsureInitialized(); return &AndroidInfoFactory_Instance }

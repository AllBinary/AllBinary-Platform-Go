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

type GDResources struct {
    ResourceStringArray []string
    CurrentLayoutRequiredTotal int
}

var GDResources_Instance *GDResources 

func (this *GDResources) initFields() {
    this.ResourceStringArray = []string{}
    
}

func NewGDResources() *GDResources {
javaObject := new(GDResources)
 return JavaInit_NewGDResources(javaObject, javaObject) }
func JavaInit_NewGDResources(this *GDResources, javaSelf any) *GDResources {
GDResources_EnsureInitialized()

    
    this.initFields()
    return this
}


func GDResources_GetInstance() *GDResources {
GDResources_EnsureInitialized()

        return (*GDResources_Instance_Access())
}


var GDResources_classInit JavaClassInit
func GDResources_EnsureInitialized() {
GDResources_classInit.Ensure(func() {
GDResources_Instance = NewGDResources()
})
}
func GDResources_Instance_Access() **GDResources { GDResources_EnsureInitialized(); return &GDResources_Instance }

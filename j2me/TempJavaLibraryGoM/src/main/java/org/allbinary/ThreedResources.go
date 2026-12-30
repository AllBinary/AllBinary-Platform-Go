/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type ThreedResources struct {
}

var ThreedResources_ThreedResources *ThreedResources 

func NewThreedResources() *ThreedResources {
javaObject := new(ThreedResources)
 return JavaInit_NewThreedResources(javaObject, javaObject) }
func JavaInit_NewThreedResources(this *ThreedResources, javaSelf any) *ThreedResources {
ThreedResources_EnsureInitialized()

    
    return this
}


func ThreedResources_GetThreedResources() *ThreedResources {
ThreedResources_EnsureInitialized()

        return (*ThreedResources_ThreedResources_Access())
}


func (this *ThreedResources) Add() {
}


var ThreedResources_classInit JavaClassInit
func ThreedResources_EnsureInitialized() {
ThreedResources_classInit.Ensure(func() {
ThreedResources_ThreedResources = NewThreedResources()
})
}
func ThreedResources_ThreedResources_Access() **ThreedResources { ThreedResources_EnsureInitialized(); return &ThreedResources_ThreedResources }

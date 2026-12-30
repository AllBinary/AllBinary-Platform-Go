/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type SpecialGameInputFactory struct {
}

var SpecialGameInputFactory_NO_SPECIAL_GAME_INPUT ISpecialGameInput 

func NewSpecialGameInputFactory() *SpecialGameInputFactory {
javaObject := new(SpecialGameInputFactory)
 return JavaInit_NewSpecialGameInputFactory(javaObject, javaObject) }
func JavaInit_NewSpecialGameInputFactory(this *SpecialGameInputFactory, javaSelf any) *SpecialGameInputFactory {
SpecialGameInputFactory_EnsureInitialized()

    
    return this
}

var SpecialGameInputFactory_classInit JavaClassInit
func SpecialGameInputFactory_EnsureInitialized() {
SpecialGameInputFactory_classInit.Ensure(func() {
SpecialGameInputFactory_NO_SPECIAL_GAME_INPUT = NewSpecialGameInput()
})
}
func SpecialGameInputFactory_NO_SPECIAL_GAME_INPUT_Access() *ISpecialGameInput { SpecialGameInputFactory_EnsureInitialized(); return &SpecialGameInputFactory_NO_SPECIAL_GAME_INPUT }

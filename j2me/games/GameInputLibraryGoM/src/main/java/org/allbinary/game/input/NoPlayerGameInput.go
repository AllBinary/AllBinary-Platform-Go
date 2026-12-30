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

type NoPlayerGameInput struct {
    PlayerGameInput
}

var NoPlayerGameInput_SINGLETON *NoPlayerGameInput 


func NoPlayerGameInput_GetInstance() *NoPlayerGameInput {
NoPlayerGameInput_EnsureInitialized()

        return (*NoPlayerGameInput_SINGLETON_Access())
}


func NewNoPlayerGameInput() *NoPlayerGameInput {
javaObject := new(NoPlayerGameInput)
 return JavaInit_NewNoPlayerGameInput(javaObject, javaObject) }
func JavaInit_NewNoPlayerGameInput(this *NoPlayerGameInput, javaSelf any) *NoPlayerGameInput {
NoPlayerGameInput_EnsureInitialized()

    
        JavaInit_NewPlayerGameInput(&this.PlayerGameInput, javaSelf, NewBasicArrayListD(), NewBasicArrayListD(), -1)
    return this
}


// synchronized
func (this *NoPlayerGameInput) OnDownGameKeyEvent(gameKeyEvent *GameKeyEvent) {
}


// synchronized
func (this *NoPlayerGameInput) OnUpGameKeyEvent(gameKeyEvent *GameKeyEvent) {
}


var NoPlayerGameInput_classInit JavaClassInit
func NoPlayerGameInput_EnsureInitialized() {
NoPlayerGameInput_classInit.Ensure(func() {
NoPlayerGameInput_SINGLETON = NewNoPlayerGameInput()
})
}
func NoPlayerGameInput_SINGLETON_Access() **NoPlayerGameInput { NoPlayerGameInput_EnsureInitialized(); return &NoPlayerGameInput_SINGLETON }

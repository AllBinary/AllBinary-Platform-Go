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

type NoMovementFactory struct {
    Movement IMovement
}

var NoMovementFactory_Instance *NoMovementFactory 

func (this *NoMovementFactory) initFields() {
    this.Movement = NewMovement()
}

func NewNoMovementFactory() *NoMovementFactory {
javaObject := new(NoMovementFactory)
 return JavaInit_NewNoMovementFactory(javaObject, javaObject) }
func JavaInit_NewNoMovementFactory(this *NoMovementFactory, javaSelf any) *NoMovementFactory {
NoMovementFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func NoMovementFactory_GetInstance() *NoMovementFactory {
NoMovementFactory_EnsureInitialized()

        return (*NoMovementFactory_Instance_Access())
}


func (this *NoMovementFactory) GetMovmentInstance() IMovement {
        return this.Movement
}

var NoMovementFactory_classInit JavaClassInit
func NoMovementFactory_EnsureInitialized() {
NoMovementFactory_classInit.Ensure(func() {
NoMovementFactory_Instance = NewNoMovementFactory()
})
}
func NoMovementFactory_Instance_Access() **NoMovementFactory { NoMovementFactory_EnsureInitialized(); return &NoMovementFactory_Instance }

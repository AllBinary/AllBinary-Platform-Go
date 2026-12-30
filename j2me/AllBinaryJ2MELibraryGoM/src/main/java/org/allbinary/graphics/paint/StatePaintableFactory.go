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

type StatePaintableFactory struct {
}

var StatePaintableFactory_Instance IStatePaintable 

func NewStatePaintableFactory() *StatePaintableFactory {
javaObject := new(StatePaintableFactory)
 return JavaInit_NewStatePaintableFactory(javaObject, javaObject) }
func JavaInit_NewStatePaintableFactory(this *StatePaintableFactory, javaSelf any) *StatePaintableFactory {
StatePaintableFactory_EnsureInitialized()

    
    return this
}


func StatePaintableFactory_GetInstance() IStatePaintable {
StatePaintableFactory_EnsureInitialized()

        return (*StatePaintableFactory_Instance_Access())
}


var StatePaintableFactory_classInit JavaClassInit
func StatePaintableFactory_EnsureInitialized() {
StatePaintableFactory_classInit.Ensure(func() {
StatePaintableFactory_Instance = NewStatePaintable()
})
}
func StatePaintableFactory_Instance_Access() *IStatePaintable { StatePaintableFactory_EnsureInitialized(); return &StatePaintableFactory_Instance }

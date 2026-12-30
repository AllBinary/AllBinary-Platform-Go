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

type PrimaryPlayerQueueFactory struct {
}

var PrimaryPlayerQueueFactory_SINGLETON *PlayerQueue 

func NewPrimaryPlayerQueueFactory() *PrimaryPlayerQueueFactory {
javaObject := new(PrimaryPlayerQueueFactory)
 return JavaInit_NewPrimaryPlayerQueueFactory(javaObject, javaObject) }
func JavaInit_NewPrimaryPlayerQueueFactory(this *PrimaryPlayerQueueFactory, javaSelf any) *PrimaryPlayerQueueFactory {
PrimaryPlayerQueueFactory_EnsureInitialized()

    
    return this
}


func PrimaryPlayerQueueFactory_GetInstance() *PlayerQueue {
PrimaryPlayerQueueFactory_EnsureInitialized()

        return (*PrimaryPlayerQueueFactory_SINGLETON_Access())
}


var PrimaryPlayerQueueFactory_classInit JavaClassInit
func PrimaryPlayerQueueFactory_EnsureInitialized() {
PrimaryPlayerQueueFactory_classInit.Ensure(func() {
PrimaryPlayerQueueFactory_SINGLETON = NewPlayerQueue(4)
})
}
func PrimaryPlayerQueueFactory_SINGLETON_Access() **PlayerQueue { PrimaryPlayerQueueFactory_EnsureInitialized(); return &PrimaryPlayerQueueFactory_SINGLETON }

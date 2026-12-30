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

type SecondaryPlayerQueueFactory struct {
}

var SecondaryPlayerQueueFactory_SINGLETON *PlayerQueue 

func NewSecondaryPlayerQueueFactory() *SecondaryPlayerQueueFactory {
javaObject := new(SecondaryPlayerQueueFactory)
 return JavaInit_NewSecondaryPlayerQueueFactory(javaObject, javaObject) }
func JavaInit_NewSecondaryPlayerQueueFactory(this *SecondaryPlayerQueueFactory, javaSelf any) *SecondaryPlayerQueueFactory {
SecondaryPlayerQueueFactory_EnsureInitialized()

    
    return this
}


func SecondaryPlayerQueueFactory_GetInstance() *PlayerQueue {
SecondaryPlayerQueueFactory_EnsureInitialized()

        return (*SecondaryPlayerQueueFactory_SINGLETON_Access())
}


var SecondaryPlayerQueueFactory_classInit JavaClassInit
func SecondaryPlayerQueueFactory_EnsureInitialized() {
SecondaryPlayerQueueFactory_classInit.Ensure(func() {
SecondaryPlayerQueueFactory_SINGLETON = NewPlayerQueue(4)
})
}
func SecondaryPlayerQueueFactory_SINGLETON_Access() **PlayerQueue { SecondaryPlayerQueueFactory_EnsureInitialized(); return &SecondaryPlayerQueueFactory_SINGLETON }

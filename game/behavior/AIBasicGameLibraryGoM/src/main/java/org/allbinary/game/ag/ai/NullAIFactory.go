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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type NullAIFactory struct {
}

// Implements ArtificialIntelligenceInterfaceFactoryInterface

var NullAIFactory_NULL_AI *NullAI 

func NewNullAIFactory() *NullAIFactory {
javaObject := new(NullAIFactory)
 return JavaInit_NewNullAIFactory(javaObject, javaObject) }
func JavaInit_NewNullAIFactory(this *NullAIFactory, javaSelf any) *NullAIFactory {
NullAIFactory_EnsureInitialized()

    
    return this
}


func (this *NullAIFactory) GetInstance(hashtable *ABHashtable[any, any], ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) ArtificialIntelligenceInterface {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

        return (*NullAIFactory_NULL_AI_Access())
}


func NullAIFactory_GetInstance() ArtificialIntelligenceInterface {
NullAIFactory_EnsureInitialized()

        return (*NullAIFactory_NULL_AI_Access())
}

var NullAIFactory_classInit JavaClassInit
func NullAIFactory_EnsureInitialized() {
NullAIFactory_classInit.Ensure(func() {
NullAIFactory_NULL_AI = NewNullAI()
})
}
func NullAIFactory_NULL_AI_Access() **NullAI { NullAIFactory_EnsureInitialized(); return &NullAIFactory_NULL_AI }

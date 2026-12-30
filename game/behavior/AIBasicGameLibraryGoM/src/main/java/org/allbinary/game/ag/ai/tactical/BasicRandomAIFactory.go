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

type BasicRandomAIFactory struct {
}

// Implements ArtificialIntelligenceInterfaceFactoryInterface


func NewBasicRandomAIFactory() *BasicRandomAIFactory {
javaObject := new(BasicRandomAIFactory)
 return JavaInit_NewBasicRandomAIFactory(javaObject, javaObject) }
func JavaInit_NewBasicRandomAIFactory(this *BasicRandomAIFactory, javaSelf any) *BasicRandomAIFactory {
    
    return this
}


// throws Exception
func (this *BasicRandomAIFactory) GetInstance(hashtable *ABHashtable[any, any], ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) ArtificialIntelligenceInterface {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

        var visitor IVisitor = func() IVisitor { value := any(hashtable.Get(func() any { value := any((*BasicAI_AI_VISITOR_Access())); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero IVisitor; return zero }; return value.(IVisitor) }(); _ = visitor
        if visitor == nil {
            panic(errors.New(JavaDesktopString("No Visitor Provided")))
        }
        var inputProbability *InputProbability = func() *InputProbability { value := any(hashtable.Get(func() any { value := any((*InputProbability_INPUT_PROBABILITY_Access())); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero *InputProbability; return zero }; return value.(*InputProbability) }(); _ = inputProbability
        return NewBasicRandomAI(ownerLayerInterface, gameInput, inputProbability, visitor)
}

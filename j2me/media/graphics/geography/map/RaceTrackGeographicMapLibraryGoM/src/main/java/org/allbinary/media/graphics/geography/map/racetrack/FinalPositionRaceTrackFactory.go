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

type FinalPositionRaceTrackFactory struct {
}

var FinalPositionRaceTrackFactory_CLASS_LOCK_OBJECT *SynchObject 
var FinalPositionRaceTrackFactory_FIRST_POSITION int = 1
var FinalPositionRaceTrackFactory_Index int 


func NewFinalPositionRaceTrackFactory() *FinalPositionRaceTrackFactory {
javaObject := new(FinalPositionRaceTrackFactory)
 return JavaInit_NewFinalPositionRaceTrackFactory(javaObject, javaObject) }
func JavaInit_NewFinalPositionRaceTrackFactory(this *FinalPositionRaceTrackFactory, javaSelf any) *FinalPositionRaceTrackFactory {
FinalPositionRaceTrackFactory_EnsureInitialized()

    
    return this
}


func FinalPositionRaceTrackFactory_GetInstance() int {
FinalPositionRaceTrackFactory_EnsureInitialized()

        { // synchronized (FinalPositionRaceTrackFactory_CLASS_LOCK_OBJECT)
            return Java_PostIncrement(&(*FinalPositionRaceTrackFactory_Index_Access()))
        }
    panic("unreachable")
}


func FinalPositionRaceTrackFactory_Reset() {
FinalPositionRaceTrackFactory_EnsureInitialized()

        { // synchronized (FinalPositionRaceTrackFactory_CLASS_LOCK_OBJECT)
            (*FinalPositionRaceTrackFactory_Index_Access()) = FinalPositionRaceTrackFactory_FIRST_POSITION
        }
}

var FinalPositionRaceTrackFactory_classInit JavaClassInit
func FinalPositionRaceTrackFactory_EnsureInitialized() {
FinalPositionRaceTrackFactory_classInit.Ensure(func() {
FinalPositionRaceTrackFactory_CLASS_LOCK_OBJECT = NewSynchObject()
FinalPositionRaceTrackFactory_Index = FinalPositionRaceTrackFactory_FIRST_POSITION
})
}
func FinalPositionRaceTrackFactory_CLASS_LOCK_OBJECT_Access() **SynchObject { FinalPositionRaceTrackFactory_EnsureInitialized(); return &FinalPositionRaceTrackFactory_CLASS_LOCK_OBJECT }
func FinalPositionRaceTrackFactory_Index_Access() *int { FinalPositionRaceTrackFactory_EnsureInitialized(); return &FinalPositionRaceTrackFactory_Index }

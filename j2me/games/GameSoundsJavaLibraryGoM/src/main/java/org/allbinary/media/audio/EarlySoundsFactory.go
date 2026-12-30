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

type EarlySoundsFactory struct {
    BaseSoundsFactory
}

var EarlySoundsFactory_Instance *EarlySoundsFactory 

func NewEarlySoundsFactory() *EarlySoundsFactory {
javaObject := new(EarlySoundsFactory)
 return JavaInit_NewEarlySoundsFactory(javaObject, javaObject) }
func JavaInit_NewEarlySoundsFactory(this *EarlySoundsFactory, javaSelf any) *EarlySoundsFactory {
EarlySoundsFactory_EnsureInitialized()

    
    JavaInit_NewBaseSoundsFactory(&this.BaseSoundsFactory, javaSelf)
    return this
}


// throws Exception
func (this *EarlySoundsFactory) GetSoundInterfaceArray() []ISound {
        var soundInterfaceArray []ISound = make([]ISound, 2); _ = soundInterfaceArray
        var index int = 0; _ = index
        soundInterfaceArray[Java_PostIncrement(&index)] = SelectSound_GetInstance()
        soundInterfaceArray[Java_PostIncrement(&index)] = ErrorSound_GetInstance()
        return soundInterfaceArray
}


func EarlySoundsFactory_GetInstance() *EarlySoundsFactory {
EarlySoundsFactory_EnsureInitialized()

        return (*EarlySoundsFactory_Instance_Access())
}


var EarlySoundsFactory_classInit JavaClassInit
func EarlySoundsFactory_EnsureInitialized() {
EarlySoundsFactory_classInit.Ensure(func() {
EarlySoundsFactory_Instance = NewEarlySoundsFactory()
})
}
func EarlySoundsFactory_Instance_Access() **EarlySoundsFactory { EarlySoundsFactory_EnsureInitialized(); return &EarlySoundsFactory_Instance }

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

//Use 8hz16bitmono for most J2ME
type SelectSound struct {
    CompositeSound
}

var SelectSound_SoundInterface ISound 


func NewSelectSound() *SelectSound {
javaObject := new(SelectSound)
 return JavaInit_NewSelectSound(javaObject, javaObject) }
func JavaInit_NewSelectSound(this *SelectSound, javaSelf any) *SelectSound {
SelectSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/select.wav")
    return this
}


func SelectSound_GetInstance() ISound {
SelectSound_EnsureInitialized()

        return (*SelectSound_SoundInterface_Access())
}


var SelectSound_classInit JavaClassInit
func SelectSound_EnsureInitialized() {
SelectSound_classInit.Ensure(func() {
SelectSound_SoundInterface = NewSelectSound()
})
}
func SelectSound_SoundInterface_Access() *ISound { SelectSound_EnsureInitialized(); return &SelectSound_SoundInterface }

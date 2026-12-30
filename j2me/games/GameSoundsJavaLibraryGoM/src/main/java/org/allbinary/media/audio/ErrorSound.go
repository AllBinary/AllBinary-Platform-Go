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

type ErrorSound struct {
    CompositeSound
}

var ErrorSound_SoundInterface ISound 


func NewErrorSound() *ErrorSound {
javaObject := new(ErrorSound)
 return JavaInit_NewErrorSound(javaObject, javaObject) }
func JavaInit_NewErrorSound(this *ErrorSound, javaSelf any) *ErrorSound {
ErrorSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/error.wav")
    return this
}


func ErrorSound_GetInstance() ISound {
ErrorSound_EnsureInitialized()

        return (*ErrorSound_SoundInterface_Access())
}


var ErrorSound_classInit JavaClassInit
func ErrorSound_EnsureInitialized() {
ErrorSound_classInit.Ensure(func() {
ErrorSound_SoundInterface = NewErrorSound()
})
}
func ErrorSound_SoundInterface_Access() *ISound { ErrorSound_EnsureInitialized(); return &ErrorSound_SoundInterface }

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
type FireworksSound struct {
    CompositeSound
}

var FireworksSound_SoundInterface ISound 


func NewFireworksSound() *FireworksSound {
javaObject := new(FireworksSound)
 return JavaInit_NewFireworksSound(javaObject, javaObject) }
func JavaInit_NewFireworksSound(this *FireworksSound, javaSelf any) *FireworksSound {
FireworksSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/fireworks.wav")
    return this
}


func FireworksSound_GetInstance() ISound {
FireworksSound_EnsureInitialized()

        return (*FireworksSound_SoundInterface_Access())
}


var FireworksSound_classInit JavaClassInit
func FireworksSound_EnsureInitialized() {
FireworksSound_classInit.Ensure(func() {
FireworksSound_SoundInterface = NewFireworksSound()
})
}
func FireworksSound_SoundInterface_Access() *ISound { FireworksSound_EnsureInitialized(); return &FireworksSound_SoundInterface }

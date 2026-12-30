/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2002 AllBinary 
 *  
 * By agreeing to this license you and any business entity you represent are 
 * legally bound to the AllBinary Open License Version 1 legal agreement. 
 *  
 * You may obtain the AllBinary Open License Version 1 legal agreement from 
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
 *  
 * Created By: Travis Berthelot  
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

type DowngradeSound struct {
    CompositeSound
}

var DowngradeSound_SoundInterface ISound 


func NewDowngradeSound() *DowngradeSound {
javaObject := new(DowngradeSound)
 return JavaInit_NewDowngradeSound(javaObject, javaObject) }
func JavaInit_NewDowngradeSound(this *DowngradeSound, javaSelf any) *DowngradeSound {
DowngradeSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/downgrade.wav")
    return this
}


func DowngradeSound_GetInstance() ISound {
DowngradeSound_EnsureInitialized()

        return (*DowngradeSound_SoundInterface_Access())
}

var DowngradeSound_classInit JavaClassInit
func DowngradeSound_EnsureInitialized() {
DowngradeSound_classInit.Ensure(func() {
DowngradeSound_SoundInterface = NewDowngradeSound()
})
}
func DowngradeSound_SoundInterface_Access() *ISound { DowngradeSound_EnsureInitialized(); return &DowngradeSound_SoundInterface }

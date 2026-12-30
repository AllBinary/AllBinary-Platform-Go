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

type UpgradeSound struct {
    CompositeSound
}

var UpgradeSound_SoundInterface ISound 


func NewUpgradeSound() *UpgradeSound {
javaObject := new(UpgradeSound)
 return JavaInit_NewUpgradeSound(javaObject, javaObject) }
func JavaInit_NewUpgradeSound(this *UpgradeSound, javaSelf any) *UpgradeSound {
UpgradeSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/upgrade.wav")
    return this
}


func UpgradeSound_GetInstance() ISound {
UpgradeSound_EnsureInitialized()

        return (*UpgradeSound_SoundInterface_Access())
}

var UpgradeSound_classInit JavaClassInit
func UpgradeSound_EnsureInitialized() {
UpgradeSound_classInit.Ensure(func() {
UpgradeSound_SoundInterface = NewUpgradeSound()
})
}
func UpgradeSound_SoundInterface_Access() *ISound { UpgradeSound_EnsureInitialized(); return &UpgradeSound_SoundInterface }

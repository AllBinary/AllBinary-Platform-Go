/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type NullAudioFormat struct {
}

var NullAudioFormat_NULL_AUDIO_FORMAT *AudioFormat 

func NewNullAudioFormat() *NullAudioFormat {
javaObject := new(NullAudioFormat)
 return JavaInit_NewNullAudioFormat(javaObject, javaObject) }
func JavaInit_NewNullAudioFormat(this *NullAudioFormat, javaSelf any) *NullAudioFormat {
NullAudioFormat_EnsureInitialized()

    
    return this
}

var NullAudioFormat_classInit JavaClassInit
func NullAudioFormat_EnsureInitialized() {
NullAudioFormat_classInit.Ensure(func() {
NullAudioFormat_NULL_AUDIO_FORMAT = NewAudioFormat(AudioFormat_Encoding.PCM_UNSIGNED, 0.0, 0, 0, 0, 0.0, false)
})
}
func NullAudioFormat_NULL_AUDIO_FORMAT_Access() **AudioFormat { NullAudioFormat_EnsureInitialized(); return &NullAudioFormat_NULL_AUDIO_FORMAT }

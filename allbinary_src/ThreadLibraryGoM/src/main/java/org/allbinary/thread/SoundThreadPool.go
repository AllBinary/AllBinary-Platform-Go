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

type SoundThreadPool struct {
}

var SoundThreadPool_Instance IThreadPool 

func NewSoundThreadPool() *SoundThreadPool {
javaObject := new(SoundThreadPool)
 return JavaInit_NewSoundThreadPool(javaObject, javaObject) }
func JavaInit_NewSoundThreadPool(this *SoundThreadPool, javaSelf any) *SoundThreadPool {
SoundThreadPool_EnsureInitialized()

    
    return this
}


func SoundThreadPool_GetInstance() IThreadPool {
SoundThreadPool_EnsureInitialized()

        return (*SoundThreadPool_Instance_Access())
}


var SoundThreadPool_classInit JavaClassInit
func SoundThreadPool_EnsureInitialized() {
SoundThreadPool_classInit.Ensure(func() {
SoundThreadPool_Instance = NewThreadPool("Sound", 1, (*ThreadPool_NORMAL_PRIORITY_Access()))
})
}
func SoundThreadPool_Instance_Access() *IThreadPool { SoundThreadPool_EnsureInitialized(); return &SoundThreadPool_Instance }

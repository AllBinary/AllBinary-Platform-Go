/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type MusicThreadPool struct {
    ThreadPool
}

var MusicThreadPool_THREAD_POOL IThreadPool 


func MusicThreadPool_GetInstance() IThreadPool {
MusicThreadPool_EnsureInitialized()

        return (*MusicThreadPool_THREAD_POOL_Access())
}


func NewMusicThreadPool(poolName string, numThreads int, priority int) *MusicThreadPool {
javaObject := new(MusicThreadPool)
 return JavaInit_NewMusicThreadPool(javaObject, javaObject, poolName, numThreads, priority) }
func JavaInit_NewMusicThreadPool(this *MusicThreadPool, javaSelf any, poolName string, numThreads int, priority int) *MusicThreadPool {
MusicThreadPool_EnsureInitialized()

    
        JavaInit_NewThreadPool(&this.ThreadPool, javaSelf, poolName, numThreads, priority)
    return this
}


func (this *MusicThreadPool) RunTask(task Runnable) {
        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(StringUtil_GetInstance().ToString(task)).Appendlong(time.Now().UnixMilli())), this, this.ThreadPoolStrings.ADD_TASK)
        this.ThreadPool.RunTask(task)
}


func (this *MusicThreadPool) StartTask(task Runnable) {
        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(this.ThreadPoolStrings.START_TASK).Append(StringUtil_GetInstance().ToString(task)).Appendlong(time.Now().UnixMilli())), this, this.CommonStrings.RUN)
}


func (this *MusicThreadPool) CompletedTask(task Runnable) {
        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(this.ThreadPoolStrings.COMPLETE_TASK).Append(StringUtil_GetInstance().ToString(task)).Appendlong(time.Now().UnixMilli())), this, this.CommonStrings.RUN)
}


var MusicThreadPool_classInit JavaClassInit
func MusicThreadPool_EnsureInitialized() {
MusicThreadPool_classInit.Ensure(func() {
MusicThreadPool_THREAD_POOL = NewThreadPool("Music", 2, (*ThreadPool_NORMAL_PRIORITY_Access()))
})
}
func MusicThreadPool_THREAD_POOL_Access() *IThreadPool { MusicThreadPool_EnsureInitialized(); return &MusicThreadPool_THREAD_POOL }

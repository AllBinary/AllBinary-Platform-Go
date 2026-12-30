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

//This is mainly for network communications.
type SecondaryThreadPool struct {
    ThreadPool
}

var SecondaryThreadPool_Instance IThreadPool 


func SecondaryThreadPool_GetInstance() IThreadPool {
SecondaryThreadPool_EnsureInitialized()

        return (*SecondaryThreadPool_Instance_Access())
}


func NewSecondaryThreadPool(poolName string, numThreads int, priority int) *SecondaryThreadPool {
javaObject := new(SecondaryThreadPool)
 return JavaInit_NewSecondaryThreadPool(javaObject, javaObject, poolName, numThreads, priority) }
func JavaInit_NewSecondaryThreadPool(this *SecondaryThreadPool, javaSelf any, poolName string, numThreads int, priority int) *SecondaryThreadPool {
SecondaryThreadPool_EnsureInitialized()

    
        JavaInit_NewThreadPool(&this.ThreadPool, javaSelf, poolName, numThreads, priority)
    return this
}


func (this *SecondaryThreadPool) RunTask(task Runnable) {
        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(StringUtil_GetInstance().ToString(task)).Appendlong(time.Now().UnixMilli())), this, this.ThreadPoolStrings.ADD_TASK)
        this.ThreadPool.RunTask(task)
}


func (this *SecondaryThreadPool) StartTask(task Runnable) {
        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(this.ThreadPoolStrings.START_TASK).Append(StringUtil_GetInstance().ToString(task)).Appendlong(time.Now().UnixMilli())), this, this.CommonStrings.RUN)
}


func (this *SecondaryThreadPool) CompletedTask(task Runnable) {
        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append(this.ThreadPoolStrings.COMPLETE_TASK).Append(StringUtil_GetInstance().ToString(task)).Appendlong(time.Now().UnixMilli())), this, this.CommonStrings.RUN)
}


var SecondaryThreadPool_classInit JavaClassInit
func SecondaryThreadPool_EnsureInitialized() {
SecondaryThreadPool_classInit.Ensure(func() {
SecondaryThreadPool_Instance = NewSecondaryThreadPool("Secondary", 1, (*ThreadPool_NORMAL_PRIORITY_Access()))
})
}
func SecondaryThreadPool_Instance_Access() *IThreadPool { SecondaryThreadPool_EnsureInitialized(); return &SecondaryThreadPool_Instance }

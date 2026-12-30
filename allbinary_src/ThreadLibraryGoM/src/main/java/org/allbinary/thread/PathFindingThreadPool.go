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
type PathFindingThreadPool struct {
    ThreadPool
}

var PathFindingThreadPool_Instance IThreadPool 


func PathFindingThreadPool_GetInstance() IThreadPool {
PathFindingThreadPool_EnsureInitialized()

        return (*PathFindingThreadPool_Instance_Access())
}


func NewPathFindingThreadPool(poolName string, numThreads int, priority int) *PathFindingThreadPool {
javaObject := new(PathFindingThreadPool)
 return JavaInit_NewPathFindingThreadPool(javaObject, javaObject, poolName, numThreads, priority) }
func JavaInit_NewPathFindingThreadPool(this *PathFindingThreadPool, javaSelf any, poolName string, numThreads int, priority int) *PathFindingThreadPool {
PathFindingThreadPool_EnsureInitialized()

    
        JavaInit_NewThreadPool(&this.ThreadPool, javaSelf, poolName, numThreads, (*ThreadPool_NORMAL_PRIORITY_Access()))
    return this
}


func (this *PathFindingThreadPool) RunTaskWithPriority(task PriorityRunnable) {
task = JavaDesktopDynamic(task)

        this.ThreadPool.RunTaskWithPriority(task)
}


func (this *PathFindingThreadPool) RunTask(task Runnable) {
        this.ThreadPool.RunTask(task)
}


func (this *PathFindingThreadPool) StartTask(task Runnable) {
}


func (this *PathFindingThreadPool) CompletedTask(task Runnable) {
}


var PathFindingThreadPool_classInit JavaClassInit
func PathFindingThreadPool_EnsureInitialized() {
PathFindingThreadPool_classInit.Ensure(func() {
PathFindingThreadPool_Instance = NewPathFindingThreadPool("PathFinding", 1, 1)
})
}
func PathFindingThreadPool_Instance_Access() *IThreadPool { PathFindingThreadPool_EnsureInitialized(); return &PathFindingThreadPool_Instance }

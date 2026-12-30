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

type ARunnable struct {
javaDesktopSelf any

}

// Implements Runnable

// The Java class ARunnable has subclasses so its variables are this interface
type IARunnable interface {
    ARunnable_() *ARunnable
    Run()
}

func (this *ARunnable) ARunnable_() *ARunnable {
    return this
}


func NewARunnable() *ARunnable {
javaObject := new(ARunnable)
 return JavaInit_NewARunnable(javaObject, javaObject) }
func JavaInit_NewARunnable(this *ARunnable, javaSelf any) *ARunnable {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *ARunnable) Run() {
}

func (this *ARunnable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ARunnable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }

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

type GLHolder struct {
javaDesktopSelf any

    IsCreated bool
}


func (this *GLHolder) initFields() {
    this.IsCreated = true
}


func NewGLHolder() *GLHolder {
javaObject := new(GLHolder)
 return JavaInit_NewGLHolder(javaObject, javaObject) }
func JavaInit_NewGLHolder(this *GLHolder, javaSelf any) *GLHolder {
this.javaDesktopSelf = javaSelf

    
    this.initFields()
    return this
}


func (this *GLHolder) RunOnSurfaceCreated(renderer any) {
}


func (this *GLHolder) RunOnSurfaceChanged(renderer any, width int, height int) {
}


func (this *GLHolder) Run(renderer any) {
}


func (this *GLHolder) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *GLHolder) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }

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

type TextChangeListener struct {
}

var TextChangeListener_Instance *TextChangeListener 

func NewTextChangeListener() *TextChangeListener {
javaObject := new(TextChangeListener)
 return JavaInit_NewTextChangeListener(javaObject, javaObject) }
func JavaInit_NewTextChangeListener(this *TextChangeListener, javaSelf any) *TextChangeListener {
TextChangeListener_EnsureInitialized()

    
    return this
}


func TextChangeListener_GetInstance() *TextChangeListener {
TextChangeListener_EnsureInitialized()

        return (*TextChangeListener_Instance_Access())
}


func (this *TextChangeListener) OnMeasure() {
}


var TextChangeListener_classInit JavaClassInit
func TextChangeListener_EnsureInitialized() {
TextChangeListener_classInit.Ensure(func() {
TextChangeListener_Instance = NewTextChangeListener()
})
}
func TextChangeListener_Instance_Access() **TextChangeListener { TextChangeListener_EnsureInitialized(); return &TextChangeListener_Instance }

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

type NullAllBinaryGameCanvas struct {
}

// Implements AllBinaryGameCanvasInterface

var NullAllBinaryGameCanvas_NULL_ALLBINARY_GAME_CANVAS *NullAllBinaryGameCanvas 

func NewNullAllBinaryGameCanvas() *NullAllBinaryGameCanvas {
javaObject := new(NullAllBinaryGameCanvas)
 return JavaInit_NewNullAllBinaryGameCanvas(javaObject, javaObject) }
func JavaInit_NewNullAllBinaryGameCanvas(this *NullAllBinaryGameCanvas, javaSelf any) *NullAllBinaryGameCanvas {
NullAllBinaryGameCanvas_EnsureInitialized()

    
    return this
}


func (this *NullAllBinaryGameCanvas) GetLayerManager() IAllBinaryGameLayerManager {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullAllBinaryGameCanvas) AddCommand(cmd ICommand) {
cmd = JavaDesktopDynamic(cmd)

        panic(errors.New(fmt.Sprint()))
}


func (this *NullAllBinaryGameCanvas) GetHeight() int {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullAllBinaryGameCanvas) GetWidth() int {
        panic(errors.New(fmt.Sprint()))
}


func (this *NullAllBinaryGameCanvas) RemoveCommand(cmd ICommand) {
cmd = JavaDesktopDynamic(cmd)

        panic(errors.New(fmt.Sprint()))
}


func (this *NullAllBinaryGameCanvas) SetCommandListener(l CommandListener) {
l = JavaDesktopDynamic(l)

        panic(errors.New(fmt.Sprint()))
}

var NullAllBinaryGameCanvas_classInit JavaClassInit
func NullAllBinaryGameCanvas_EnsureInitialized() {
NullAllBinaryGameCanvas_classInit.Ensure(func() {
NullAllBinaryGameCanvas_NULL_ALLBINARY_GAME_CANVAS = NewNullAllBinaryGameCanvas()
})
}
func NullAllBinaryGameCanvas_NULL_ALLBINARY_GAME_CANVAS_Access() **NullAllBinaryGameCanvas { NullAllBinaryGameCanvas_EnsureInitialized(); return &NullAllBinaryGameCanvas_NULL_ALLBINARY_GAME_CANVAS }

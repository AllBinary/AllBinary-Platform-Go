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

type CanvasDrawLineString struct {
    DrawStringUtil *DrawStringUtil
    MyFontProcessor IMyFontProcessor
    X int
    Y int
    FontHeight int
}

// Implements UpdateMyFontInterface

var CanvasDrawLineString_NULL_CANVAS_DRAW_LINE_STRING *CanvasDrawLineString 

func (this *CanvasDrawLineString) initFields() {
    this.DrawStringUtil = DrawStringUtil_GetInstance()
    this.MyFontProcessor = NewUpdateMyFontProcessor(this)
    
    
    this.FontHeight = 0
}


func NewCanvasDrawLineString(x int, y int) *CanvasDrawLineString {
javaObject := new(CanvasDrawLineString)
 return JavaInit_NewCanvasDrawLineString(javaObject, javaObject, x, y) }
func JavaInit_NewCanvasDrawLineString(this *CanvasDrawLineString, javaSelf any, x int, y int) *CanvasDrawLineString {
CanvasDrawLineString_EnsureInitialized()

    
    this.initFields()
        this.X = x
        this.Y = y
    return this
}


func (this *CanvasDrawLineString) UpdateMeasurement(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        var font IFont = graphics.GetFont(); _ = font
        this.FontHeight = font.GetHeight()
        this.MyFontProcessor = MyFontProcessor_GetInstance()
}


func (this *CanvasDrawLineString) Paint(graphics IGraphics, string_ string, line int) {
graphics = JavaDesktopDynamic(graphics)

        this.MyFontProcessor.Process(graphics)
        this.DrawStringUtil.DrawCenterString(graphics, string_, 0, len(string_), this.X, this.Y + (line * this.FontHeight))
}

var CanvasDrawLineString_classInit JavaClassInit
func CanvasDrawLineString_EnsureInitialized() {
CanvasDrawLineString_classInit.Ensure(func() {
CanvasDrawLineString_NULL_CANVAS_DRAW_LINE_STRING = NewCanvasDrawLineString(0, 0)
})
}
func CanvasDrawLineString_NULL_CANVAS_DRAW_LINE_STRING_Access() **CanvasDrawLineString { CanvasDrawLineString_EnsureInitialized(); return &CanvasDrawLineString_NULL_CANVAS_DRAW_LINE_STRING }

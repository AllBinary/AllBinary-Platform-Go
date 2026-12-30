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

type MyFontProcessor struct {
javaDesktopSelf any

    FontLoaded bool
}

// The Java class MyFontProcessor has subclasses so its variables are this interface
type IMyFontProcessor interface {
    MyFontProcessor_() *MyFontProcessor
    IsFontLoaded() bool
    SetFontLoaded(fontLoaded bool)
    Process(graphics IGraphics)
}

func (this *MyFontProcessor) MyFontProcessor_() *MyFontProcessor {
    return this
}

var MyFontProcessor_Instance IMyFontProcessor 

func (this *MyFontProcessor) initFields() {
    this.FontLoaded = false
}

func NewMyFontProcessor() *MyFontProcessor {
javaObject := new(MyFontProcessor)
 return JavaInit_NewMyFontProcessor(javaObject, javaObject) }
func JavaInit_NewMyFontProcessor(this *MyFontProcessor, javaSelf any) *MyFontProcessor {
this.javaDesktopSelf = javaSelf

MyFontProcessor_EnsureInitialized()

    
    this.initFields()
    return this
}


func MyFontProcessor_DefaultCharWidth(font IFont) int {
font = JavaDesktopDynamic(font)

MyFontProcessor_EnsureInitialized()

        return font.CharWidth('C')
}


func MyFontProcessor_DefaultStringWidth(font IFont, size int) int {
font = JavaDesktopDynamic(font)

MyFontProcessor_EnsureInitialized()

        return MyFontProcessor_DefaultCharWidth(font) * size
}


func MyFontProcessor_GetInstance() IMyFontProcessor {
MyFontProcessor_EnsureInitialized()

        return (*MyFontProcessor_Instance_Access())
}


func (this *MyFontProcessor) IsFontLoaded() bool {
        return this.FontLoaded
}


func (this *MyFontProcessor) SetFontLoaded(fontLoaded bool) {
        this.FontLoaded = fontLoaded
}


func (this *MyFontProcessor) Process(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}

var MyFontProcessor_classInit JavaClassInit
func MyFontProcessor_EnsureInitialized() {
MyFontProcessor_classInit.Ensure(func() {
MyFontProcessor_Instance = NewMyFontProcessor()
})
}
func MyFontProcessor_Instance_Access() *IMyFontProcessor { MyFontProcessor_EnsureInitialized(); return &MyFontProcessor_Instance }

func (this *MyFontProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *MyFontProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }

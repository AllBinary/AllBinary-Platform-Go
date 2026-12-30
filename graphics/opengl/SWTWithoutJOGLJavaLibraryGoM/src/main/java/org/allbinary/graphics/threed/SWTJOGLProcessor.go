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

//SWTWithoutJOGL
type SWTJOGLProcessor struct {
    GlHolder *GLHolder
}

// Implements Runnable

var SWTJOGLProcessor_Instance *SWTJOGLProcessor 

func (this *SWTJOGLProcessor) initFields() {
    this.GlHolder = &NewSWTJOGLProcessor_Anonymous1(this, NewGLHolder()).GLHolder
}

func NewSWTJOGLProcessor() *SWTJOGLProcessor {
javaObject := new(SWTJOGLProcessor)
 return JavaInit_NewSWTJOGLProcessor(javaObject, javaObject) }
func JavaInit_NewSWTJOGLProcessor(this *SWTJOGLProcessor, javaSelf any) *SWTJOGLProcessor {
SWTJOGLProcessor_EnsureInitialized()

    
    this.initFields()
    return this
}


func SWTJOGLProcessor_GetInstance() *SWTJOGLProcessor {
SWTJOGLProcessor_EnsureInitialized()

        return (*SWTJOGLProcessor_Instance_Access())
}


func (this *SWTJOGLProcessor) Init(display any, comp any) {
}


func (this *SWTJOGLProcessor) IsHolderCreated() bool {
        return this.GlHolder.IsCreated
}


func (this *SWTJOGLProcessor) SetRenderer(renderer any) {
}


func (this *SWTJOGLProcessor) IsJOGL() bool {
        return false
}


func (this *SWTJOGLProcessor) CreateSurface() {
}


func (this *SWTJOGLProcessor) OnSurfaceCreated() {
}


func (this *SWTJOGLProcessor) OnSurfaceChangedForEvent(event any) {
}


func (this *SWTJOGLProcessor) OnSurfaceChanged() {
}


func (this *SWTJOGLProcessor) OnSurfaceChangedWH(width int, height int) {
}


func (this *SWTJOGLProcessor) AddListener() {
}


func (this *SWTJOGLProcessor) AddListeners(midlet IMIDlet) {
midlet = JavaDesktopDynamic(midlet)

}


func (this *SWTJOGLProcessor) Run() {
}


func (this *SWTJOGLProcessor) Clear() {
}


func (this *SWTJOGLProcessor) SetCustom(width int, height int, ratio float32) {
}


func (this *SWTJOGLProcessor) SetRatioProcessor(ratioProcessor IRatioProcessor) {
ratioProcessor = JavaDesktopDynamic(ratioProcessor)

}


func (this *SWTJOGLProcessor) CharWidth(font IFont, ch rune) int {
font = JavaDesktopDynamic(font)

        panic(errors.New(fmt.Sprint()))
}


func (this *SWTJOGLProcessor) CharsWidth(font IFont, ch []rune, offset int, length int) int {
font = JavaDesktopDynamic(font)

        panic(errors.New(fmt.Sprint()))
}


func (this *SWTJOGLProcessor) StringWidth(font IFont, str string) int {
font = JavaDesktopDynamic(font)

        panic(errors.New(fmt.Sprint()))
}


func (this *SWTJOGLProcessor) SubstringWidth(font IFont, str string, offset int, len_ int) int {
font = JavaDesktopDynamic(font)

        panic(errors.New(fmt.Sprint()))
}

// Java anonymous class body: new GLHolder() { ... }
type SWTJOGLProcessor_Anonymous1 struct {
    GLHolder
    Outer *SWTJOGLProcessor
}

func NewSWTJOGLProcessor_Anonymous1(outer *SWTJOGLProcessor, base *GLHolder) *SWTJOGLProcessor_Anonymous1 {
javaObject := new(SWTJOGLProcessor_Anonymous1)
 return JavaInit_NewSWTJOGLProcessor_Anonymous1(javaObject, javaObject, outer, base) }
func JavaInit_NewSWTJOGLProcessor_Anonymous1(this *SWTJOGLProcessor_Anonymous1, javaSelf any, outer *SWTJOGLProcessor, base *GLHolder) *SWTJOGLProcessor_Anonymous1 {
SWTJOGLProcessor_EnsureInitialized()

    
    this.GLHolder = *base
this.GLHolder.JavaDesktopSetSelf(javaSelf)
    this.Outer = outer
    return this
}

    func (jself *SWTJOGLProcessor_Anonymous1) Run(renderer any) {
        this := jself.Outer
        _ = this
    }


var SWTJOGLProcessor_classInit JavaClassInit
func SWTJOGLProcessor_EnsureInitialized() {
SWTJOGLProcessor_classInit.Ensure(func() {
SWTJOGLProcessor_Instance = NewSWTJOGLProcessor()
})
}
func SWTJOGLProcessor_Instance_Access() **SWTJOGLProcessor { SWTJOGLProcessor_EnsureInitialized(); return &SWTJOGLProcessor_Instance }

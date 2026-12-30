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

type TrueTypeFontUtil struct {
    TrueTypeFontUtilBase
    FontImage IOpenGLESImage
}

var TrueTypeFontUtil_Instance *TrueTypeFontUtil 

func (this *TrueTypeFontUtil) initFields() {
    this.FontImage = (*OpenGLESImage_NULL_OPENGL_IMAGE_Access())
}


func TrueTypeFontUtil_GetInstance() *TrueTypeFontUtil {
TrueTypeFontUtil_EnsureInitialized()

        return (*TrueTypeFontUtil_Instance_Access())
}


func NewTrueTypeFontUtil() *TrueTypeFontUtil {
javaObject := new(TrueTypeFontUtil)
 return JavaInit_NewTrueTypeFontUtil(javaObject, javaObject) }
func JavaInit_NewTrueTypeFontUtil(this *TrueTypeFontUtil, javaSelf any) *TrueTypeFontUtil {
TrueTypeFontUtil_EnsureInitialized()

    
        JavaInit_NewTrueTypeFontUtilBase(&this.TrueTypeFontUtilBase, javaSelf, 1)
        this.initFields()
    return this
}


func (this *TrueTypeFontUtil) GetAsTextureSize(textureSize int) int {
        panic(errors.New(fmt.Sprint()))
}


func (this *TrueTypeFontUtil) GetCellSize(cellSize int) int {
        panic(errors.New(fmt.Sprint()))
}


func (this *TrueTypeFontUtil) GetFontBitmap(filename string, fontSize int, cellSize int, basicColor *BasicColor) IImage {
        panic(errors.New(fmt.Sprint()))
}


func (this *TrueTypeFontUtil) SaveFontAtlasAsFile() {
}


func (this *TrueTypeFontUtil) GetFontBitmapGL(gl GL10, filename string, cellSize int, basicColor *BasicColor) IImage {
gl = JavaDesktopDynamic(gl)

        panic(errors.New(fmt.Sprint()))
}


func (this *TrueTypeFontUtil) GetFontWidths(filename string, fontSize int) []int {
        panic(errors.New(fmt.Sprint()))
}


var TrueTypeFontUtil_classInit JavaClassInit
func TrueTypeFontUtil_EnsureInitialized() {
TrueTypeFontUtil_classInit.Ensure(func() {
TrueTypeFontUtil_Instance = NewTrueTypeFontUtil()
})
}
func TrueTypeFontUtil_Instance_Access() **TrueTypeFontUtil { TrueTypeFontUtil_EnsureInitialized(); return &TrueTypeFontUtil_Instance }

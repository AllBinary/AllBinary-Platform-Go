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

//like microemu-playn, so the languages without overloading can be generated. The J2ME version uses the MIDP overloads.
type MIDPUtil struct {
}

var MIDPUtil_Instance *MIDPUtil 

func NewMIDPUtil() *MIDPUtil {
javaObject := new(MIDPUtil)
 return JavaInit_NewMIDPUtil(javaObject, javaObject) }
func JavaInit_NewMIDPUtil(this *MIDPUtil, javaSelf any) *MIDPUtil {
MIDPUtil_EnsureInitialized()

    
    return this
}


func MIDPUtil_GetInstance() *MIDPUtil {
MIDPUtil_EnsureInitialized()

        return (*MIDPUtil_Instance_Access())
}


func (this *MIDPUtil) CreateImageWH(width int, height int) IImage {
        return Image_CreateImageWH(width, height)
}


func (this *MIDPUtil) CreateImageFromByteArray(imageData []int8, imageOffset int, imageLength int) IImage {
        return Image_CreateImageFromByteArray(imageData, imageOffset, imageLength)
}


// throws IOException
func (this *MIDPUtil) CreateImageFromInputStream(inputStream IInputStream) IImage {
        return Image_CreateImageFromInputStream(inputStream)
}


// throws IOException, MediaException
func (this *MIDPUtil) CreatePlayerFromInputStream(inputStream IInputStream, type_ string) Player {
        return Manager_CreatePlayerFromInputStream(inputStream, type_)
}


func (this *MIDPUtil) AppendItem(form IForm, item ILcduiItem) int {
form = JavaDesktopDynamic(form)

item = JavaDesktopDynamic(item)

        return form.AppendItem(item)
}


var MIDPUtil_classInit JavaClassInit
func MIDPUtil_EnsureInitialized() {
MIDPUtil_classInit.Ensure(func() {
MIDPUtil_Instance = NewMIDPUtil()
})
}
func MIDPUtil_Instance_Access() **MIDPUtil { MIDPUtil_EnsureInitialized(); return &MIDPUtil_Instance }

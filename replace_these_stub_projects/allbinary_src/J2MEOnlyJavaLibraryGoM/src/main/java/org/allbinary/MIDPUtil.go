/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2026 AllBinary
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

//like microemu-playn, so the languages without overloading can be generated. J2ME uses the MIDP overloads.
type MIDPUtil struct {
}

var MIDPUtil_Instance *MIDPUtil = NewMIDPUtil()

func NewMIDPUtil() *MIDPUtil {
    this := &MIDPUtil{}
    return this
}


func MIDPUtil_GetInstance() *MIDPUtil {
        return MIDPUtil_Instance
}


func (this *MIDPUtil) CreateImageWH(width int, height int) IImage {
        return Image_CreateImage(width, height)
}


func (this *MIDPUtil) CreateImageFromByteArray(imageData []int8, imageOffset int, imageLength int) IImage {
        return Image_CreateImage(imageData, imageOffset, imageLength)
}


// throws IOException
func (this *MIDPUtil) CreateImageFromInputStream(inputStream IInputStream) IImage {
        return Image_CreateImage(inputStream)
}


// throws IOException, MediaException
func (this *MIDPUtil) CreatePlayerFromInputStream(inputStream IInputStream, type_ string) Player {
        return Manager_CreatePlayer(inputStream, type_)
}


func (this *MIDPUtil) AppendItem(form IForm, item ILcduiItem) int {
        return form.Append(item)
}


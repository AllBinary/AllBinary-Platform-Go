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

type ChoiceGroupImageFactory struct {
    MultiOff []int8
    MultiOn []int8
    RadioOff []int8
    RadioOn []int8
    MidpUtil *MIDPUtil
    ImgMultiOffO IImage
    ImgMultiOnO IImage
    ImgRadioOffO IImage
    ImgRadioOnO IImage
    ImgMultiOff IImage
    ImgMultiOn IImage
    ImgRadioOff IImage
    ImgRadioOn IImage
    ImageArray []IImage
}

var ChoiceGroupImageFactory_Instance *ChoiceGroupImageFactory = NewChoiceGroupImageFactory()

func (this *ChoiceGroupImageFactory) initFields() {
    this.MultiOff = []int8{int8(Java_Int(-119)), 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 10, 0, 0, 0, 11, 2, 3, 0, 0, 0, 59, 0, int8(Java_Int(-12)), int8(Java_Int(-117)), 0, 0, 0, 6, 80, 76, 84, 69, int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-69)), int8(Java_Int(-69)), int8(Java_Int(-69)), int8(Java_Int(-57)), 75, int8(Java_Int(-33)), int8(Java_Int(-8)), 0, 0, 0, 30, 73, 68, 65, 84, 120, int8(Java_Int(-38)), 99, 96, 96, 96, 96, 12, 101, int8(Java_Int(-8)), int8(Java_Int(-51)), int8(Java_Int(-32)), int8(Java_Int(-64)), 32, int8(Java_Int(-64)), int8(Java_Int(-60)), int8(Java_Int(-64)), int8(Java_Int(-64)), int8(Java_Int(-128)), 11, 51, int8(Java_Int(-122)), 50, int8(Java_Int(-4)), 6, 0, 63, 116, 3, 1, 53, int8(Java_Int(-108)), 39, int8(Java_Int(-26)), 0, 0, 0, 0, 73, 69, 78, 68, int8(Java_Int(-82)), 66, 96, int8(Java_Int(-126))}
    this.MultiOn = []int8{int8(Java_Int(-119)), 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 10, 0, 0, 0, 11, 2, 3, 0, 0, 0, 59, 0, int8(Java_Int(-12)), int8(Java_Int(-117)), 0, 0, 0, 12, 80, 76, 84, 69, int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-69)), int8(Java_Int(-69)), int8(Java_Int(-69)), 106, 106, 106, 2, 2, 2, 106, int8(Java_Int(-103)), 14, int8(Java_Int(-47)), 0, 0, 0, 53, 73, 68, 65, 84, 120, int8(Java_Int(-38)), 99, 96, 96, 124, int8(Java_Int(-64)), int8(Java_Int(-16)), int8(Java_Int(-1)), int8(Java_Int(-77)), 3, int8(Java_Int(-45)), 65, int8(Java_Int(-111)), 15, 76, 12, 108, 12, 76, 12, int8(Java_Int(-4)), 12, 76, 12, 18, 12, 76, int8(Java_Int(-68)), 127, 24, int8(Java_Int(-104)), 126, 45, 96, 96, int8(Java_Int(-7)), int8(Java_Int(-11)), int8(Java_Int(-109)), int8(Java_Int(-127)), int8(Java_Int(-23)), int8(Java_Int(-65)), 3, 3, int8(Java_Int(-29)), 127, int8(Java_Int(-122)), int8(Java_Int(-113)), 0, 5, 37, 12, int8(Java_Int(-34)), 1, int8(Java_Int(-99)), int8(Java_Int(-83)), 100, 0, 0, 0, 0, 73, 69, 78, 68, int8(Java_Int(-82)), 66, 96, int8(Java_Int(-126))}
    this.RadioOff = []int8{int8(Java_Int(-119)), 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 11, 0, 0, 0, 11, 2, 3, 0, 0, 0, int8(Java_Int(-44)), int8(Java_Int(-62)), int8(Java_Int(-97)), int8(Java_Int(-75)), 0, 0, 0, 9, 80, 76, 84, 69, int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-69)), int8(Java_Int(-69)), int8(Java_Int(-69)), 106, 106, 106, int8(Java_Int(-44)), 13, int8(Java_Int(-1)), int8(Java_Int(-24)), 0, 0, 0, 42, 73, 68, 65, 84, 120, int8(Java_Int(-38)), 99, 96, 90, int8(Java_Int(-59)), int8(Java_Int(-64)), 32, int8(Java_Int(-63)), 48, int8(Java_Int(-127)), 65, int8(Java_Int(-127)), 65, int8(Java_Int(-127)), 41, int8(Java_Int(-127)), int8(Java_Int(-31)), 5, 19, 3, 3, 3, 50, 102, 80, 96, 80, 96, int8(Java_Int(-6)), int8(Java_Int(-63)), 80, int8(Java_Int(-64)), int8(Java_Int(-64)), int8(Java_Int(-76)), int8(Java_Int(-118)), 1, 0, 113, 24, 5, 61, 73, int8(Java_Int(-68)), int8(Java_Int(-100)), 98, 0, 0, 0, 0, 73, 69, 78, 68, int8(Java_Int(-82)), 66, 96, int8(Java_Int(-126))}
    this.RadioOn = []int8{int8(Java_Int(-119)), 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 11, 0, 0, 0, 11, 2, 3, 0, 0, 0, int8(Java_Int(-44)), int8(Java_Int(-62)), int8(Java_Int(-97)), int8(Java_Int(-75)), 0, 0, 0, 12, 80, 76, 84, 69, int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-1)), int8(Java_Int(-69)), int8(Java_Int(-69)), int8(Java_Int(-69)), 106, 106, 106, 2, 2, 2, 106, int8(Java_Int(-103)), 14, int8(Java_Int(-47)), 0, 0, 0, 50, 73, 68, 65, 84, 120, int8(Java_Int(-38)), 5, int8(Java_Int(-63)), 65, 13, 0, 32, 12, 4, int8(Java_Int(-63)), int8(Java_Int(-19)), int8(Java_Int(-11)), int8(Java_Int(-117)), 1, 18, 68, int8(Java_Int(-100)), 10, 52, 19, 94, 72, 64, 17, 101, int8(Java_Int(-122)), 44, int8(Java_Int(-44)), int8(Java_Int(-29)), 98, int8(Java_Int(-52)), 89, 77, int8(Java_Int(-102)), 40, 2, 85, int8(Java_Int(-95)), int8(Java_Int(-73)), int8(Java_Int(-63)), int8(Java_Int(-104)), int8(Java_Int(-63)), 37, int8(Java_Int(-117)), 15, int8(Java_Int(-40)), 119, 10, 41, 78, 26, int8(Java_Int(-79)), 59, 0, 0, 0, 0, 73, 69, 78, 68, int8(Java_Int(-82)), 66, 96, int8(Java_Int(-126))}
    this.MidpUtil = MIDPUtil_GetInstance()
    this.ImgMultiOffO = this.MidpUtil.CreateImageFromByteArray(this.MultiOff, 0, len(this.MultiOff))
    this.ImgMultiOnO = this.MidpUtil.CreateImageFromByteArray(this.MultiOn, 0, len(this.MultiOn))
    this.ImgRadioOffO = this.MidpUtil.CreateImageFromByteArray(this.RadioOff, 0, len(this.RadioOff))
    this.ImgRadioOnO = this.MidpUtil.CreateImageFromByteArray(this.RadioOn, 0, len(this.RadioOn))
    this.ImgMultiOff = this.ImgMultiOffO
    this.ImgMultiOn = this.ImgMultiOnO
    this.ImgRadioOff = this.ImgRadioOffO
    this.ImgRadioOn = this.ImgRadioOnO
    this.ImageArray = []IImage{this.ImgMultiOff, this.ImgMultiOn, this.ImgRadioOff, this.ImgRadioOn}
}

func NewChoiceGroupImageFactory() *ChoiceGroupImageFactory {
    this := &ChoiceGroupImageFactory{}
    this.initFields()
    return this
}


func ChoiceGroupImageFactory_GetInstance() *ChoiceGroupImageFactory {
        return ChoiceGroupImageFactory_Instance
}


func (this *ChoiceGroupImageFactory) GetImageArray() []IImage {
        return this.ImageArray
}


func (this *ChoiceGroupImageFactory) Init(imageArray []IImage) {
        this.ImgMultiOff = imageArray[0]
        this.ImageArray[0] = this.ImgMultiOff
        this.ImgMultiOn = imageArray[1]
        this.ImageArray[1] = this.ImgMultiOn
        this.ImgRadioOff = imageArray[2]
        this.ImageArray[2] = this.ImgRadioOff
        this.ImgRadioOn = imageArray[3]
        this.ImageArray[3] = this.ImgRadioOn
}


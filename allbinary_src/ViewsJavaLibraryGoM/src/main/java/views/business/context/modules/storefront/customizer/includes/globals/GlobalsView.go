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

type GlobalsView struct {
    HttpStoreComponentView
    LogUtil *LogUtil
    GlobalsValidation *GlobalsValidation
}

// Implements DomNodeInterface

// The Java class GlobalsView has subclasses so its variables are this interface
type IGlobalsView interface {
    IHttpStoreComponentView
    GlobalsView_() *GlobalsView
    AddDomNodeInterfaces()
    ToXmlNode(document *Document) *Node
    View() string
}

func (this *GlobalsView) GlobalsView_() *GlobalsView {
    return this
}


func (this *GlobalsView) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
}


func NewGlobalsView(transformInfoInterface TransformInfoInterface) *GlobalsView {
    this := &GlobalsView{}
        this.HttpStoreComponentView = *NewHttpStoreComponentView(transformInfoInterface)
        this.initFields()
        this.GlobalsValidation = NewGlobalsValidation(this.GetWeblisketSession().GetStoreName())
    return this
}


func (this *GlobalsView) AddDomNodeInterfaces() {
        this.AddDomNodeInterface(func() DomNodeInterface { value := any(this.GlobalsValidation); if value == nil { var zero DomNodeInterface; return zero }; return value.(DomNodeInterface) }())
}


// throws Exception
func (this *GlobalsView) ToXmlNode(document *Document) *Node {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 *Node) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().XSLLOGGINGERROR) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, "toXmlNode", e)
            }
            panic(e)
                }
            }()
            tryControl1, tryResult1 = 1, this.GlobalsValidation.ToXmlNode(document); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


// throws Exception
func (this *GlobalsView) View() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEWERROR) {
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "view()", e)
            }
            panic(e)
                }
            }()
            this.AddDomNodeInterfaces()
            tryControl1, tryResult1 = 1, this.HttpStoreComponentView.View(); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


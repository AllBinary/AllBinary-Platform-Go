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

type BillingAddressView struct {
    HttpStoreComponentView
    LogUtil *LogUtil
    Request *HttpServletRequest
    StreetAddress *StreetAddress
}

// Implements DomNodeInterface

// The Java class BillingAddressView has subclasses so its variables are this interface
type IBillingAddressView interface {
    IHttpStoreComponentView
    BillingAddressView_() *BillingAddressView
    GetRequest() *HttpServletRequest
    ToXmlNode(document *Document) *Node
    AddDomNodeInterfaces()
    View() string
}

func (this *BillingAddressView) BillingAddressView_() *BillingAddressView {
    return this
}


func (this *BillingAddressView) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    
}


func NewBillingAddressView(transformInfoInterface TransformInfoInterface) *BillingAddressView {
    this := &BillingAddressView{}
        this.HttpStoreComponentView = *NewHttpStoreComponentView(transformInfoInterface)
        this.initFields()
        this.Request = func() *HttpServletRequest { value := any(this.GetPageContext().GetRequest()); if value == nil { var zero *HttpServletRequest; return zero }; return value.(*HttpServletRequest) }()
    return this
}


func (this *BillingAddressView) GetRequest() *HttpServletRequest {
        return this.Request
}


// throws Exception
func (this *BillingAddressView) ToXmlNode(document *Document) *Node {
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
            var formNode *Node = document.CreateElement(StreetAddressData_FORM); _ = formNode
            formNode.AppendChild(this.StreetAddress.ToXmlNode(document))
            tryControl1, tryResult1 = 1, formNode; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *BillingAddressView) AddDomNodeInterfaces() {
        this.AddDomNodeInterface(func() DomNodeInterface { value := any(this); if value == nil { var zero DomNodeInterface; return zero }; return value.(DomNodeInterface) }())
        this.AddDomNodeInterface(func() DomNodeInterface { value := any(NewStatesView()); if value == nil { var zero DomNodeInterface; return zero }; return value.(DomNodeInterface) }())
}


// throws Exception
func (this *BillingAddressView) View() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().TAGHELPERERROR) {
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


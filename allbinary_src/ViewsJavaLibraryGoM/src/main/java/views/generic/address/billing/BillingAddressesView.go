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

type BillingAddressesView struct {
    HttpStoreComponentView
    LogUtil *LogUtil
    Request *HttpServletRequest
    StreetAddresses IBasicArrayList
}

// Implements DomNodeInterface

// The Java class BillingAddressesView has subclasses so its variables are this interface
type IBillingAddressesView interface {
    IHttpStoreComponentView
    BillingAddressesView_() *BillingAddressesView
    GetRequest() *HttpServletRequest
    ToXmlNode(document *Document) *Node
    AddDomNodeInterfaces()
    View() string
}

func (this *BillingAddressesView) BillingAddressesView_() *BillingAddressesView {
    return this
}


func (this *BillingAddressesView) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    
}


func NewBillingAddressesView(transformInfoInterface TransformInfoInterface) *BillingAddressesView {
    this := &BillingAddressesView{}
        this.HttpStoreComponentView = *NewHttpStoreComponentView(transformInfoInterface)
        this.initFields()
        var httpTransformInfoInterface TransformInfoHttpInterface = func() TransformInfoHttpInterface { value := any(this.GetTransformInfoInterface()); if value == nil { var zero TransformInfoHttpInterface; return zero }; return value.(TransformInfoHttpInterface) }(); _ = httpTransformInfoInterface
        this.Request = func() *HttpServletRequest { value := any(httpTransformInfoInterface.GetPageContext().GetRequest()); if value == nil { var zero *HttpServletRequest; return zero }; return value.(*HttpServletRequest) }()
    return this
}


func (this *BillingAddressesView) GetRequest() *HttpServletRequest {
        return this.Request
}


func (this *BillingAddressesView) ToXmlNode(document *Document) *Node {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 *Node) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().XSLLOGGINGERROR) {
                this.LogUtil.Put(this.CommonStrings.FAILURE, this, "toXmlNode", e)
            }
            tryControl1, tryResult1 = 1, nil; return
                }
            }()
            var billingAddressesNode *Node = document.CreateElement(BillingAddressData_MULTIPLE); _ = billingAddressesNode
            var size int = this.StreetAddresses.Size(); _ = size
            for index := int(0); index < size; index++ {
                var streetAddress *StreetAddress = func() *StreetAddress { value := any(this.StreetAddresses.Get(index)); if value == nil { var zero *StreetAddress; return zero }; return value.(*StreetAddress) }(); _ = streetAddress
                billingAddressesNode.AppendChild(streetAddress.ToXmlNode(document))
            }
            billingAddressesNode.AppendChild(ModDomHelper_CreateNameValueNodes(document, StreetAddressData_NUMBEROFADDRESSES, fmt.Sprint(int(this.StreetAddresses.Size()))))
            tryControl1, tryResult1 = 1, billingAddressesNode; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *BillingAddressesView) AddDomNodeInterfaces() {
        this.AddDomNodeInterface(func() DomNodeInterface { value := any(this); if value == nil { var zero DomNodeInterface; return zero }; return value.(DomNodeInterface) }())
}


// throws Exception
func (this *BillingAddressesView) View() string {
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


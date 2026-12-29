import { Component } from '@angular/core'
import { CommonModule } from '@angular/common'
import { FormsModule } from '@angular/forms'
import { getApiWithAuth, postApiWithAuth } from '../../../../../tool/httpRequest-auth'
import { NzTableModule } from 'ng-zorro-antd/table'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzFormModule } from 'ng-zorro-antd/form'
import moment from 'moment'
import { NzPaginationModule } from 'ng-zorro-antd/pagination'
import { Router } from '@angular/router'
import { NzSelectModule } from 'ng-zorro-antd/select'
import { QRcodeComponent } from '../../../components/qr-code/qr-code.component'
import { RepairRecordCreateComponent } from '../repair-record-create/repair-record-create.component'
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker'
import { UserStoreService } from '../../../../../state/user.service'
import { findMenuItem } from '../../../tool-function'
import { Subscription } from 'rxjs'
import { UploadDialogComponent } from '../../../components/upload-dialog-component/upload-dialog-component.component'
import { DownloadExcelTemplateComponent } from '../../../components/download-template-component/download-template-component.component'
import { DownloadExcelDataComponent } from '../../../components/download-excel-component/download-excel-data-component.component'
import { NzMessageService } from 'ng-zorro-antd/message'
import { FilterListApiSmall, ListOption } from '../../../components/filter-list-small/filter-list.component'

@Component({
    // selector: 'app-footer',
    standalone: true,
    imports: [ 
        NzSelectModule, 
        CommonModule, 
        NzFormModule, 
        NzButtonModule, 
        FormsModule, 
        NzModalModule, 
        NzTableModule, 
        NzInputModule, 
        NzPaginationModule,
        QRcodeComponent,
        RepairRecordCreateComponent,
        NzDatePickerModule,
        DownloadExcelTemplateComponent,
        UploadDialogComponent,
        DownloadExcelDataComponent,
        FilterListApiSmall
    ],
    templateUrl: './asset-list.component.html',
    styleUrl: './asset-list.component.css',
})
export class AssetListComponent {
    private rightSubscription: Subscription
    private userRightSubscription: Subscription
    constructor(
        private routeTo: Router,
        private userStoreService: UserStoreService,
        private message: NzMessageService,
    ) {
        this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Asset List', 'asset-list')
            this.userRightInside = {
                read: answer?.read ?? false,
                write: answer?.write ?? false,
                update: answer?.update ?? false,
                delete: answer?.delete ?? false,
                upload: answer?.upload ?? false
                 // keep default value
            }
            this.excelFileSetting.code = answer?.excelFunctionCode ?? ''
            this.preLoadExcelSetting()
        })

        this.userRightSubscription = this.userStoreService.user$.subscribe((data: any) => {
            this.superAdmin = data.superAdmin
            if (!(data.superAdmin || data.manager)) {
                this.searchForm.deptIds = data.deptIds
                this.searchForm.placeIds = data.placeIds
                this.loadAssetListLists()
            }
        })
    }

    ngOnDestroy() {
        if (this.userStoreService.menuRole$) {
            this.rightSubscription.unsubscribe()
        }
        if (this.userStoreService.user$) {
            this.userRightSubscription.unsubscribe()
        }
    }

    superAdmin: boolean = false

    searchForm: any = {
        page: 1,
        limit: 10,
        typeIds: [],
        placeIds: [],
        deptIds: []
    }

    userRightInside: any = {
        read: false,
        write: false,
        update: false,
        delete: false
    }


    dataLists: any[] = []
    totals: number = 0
    editFormDialog: boolean = false
    removeDialog: boolean = false
    handleId: string = ''

    ngOnInit() {
        this.loadAssetListLists()
    }

    async loadAssetListLists() {
        const res = await postApiWithAuth('/asset/asset-list/list', this.searchForm)
        this.dataLists = res.lists
        this.totals = res.total
    }

    handleRomeve(id: string) {
        this.handleId = id
        this.removeDialog = true
    }

    closeRemoveDialog() {
        this.removeDialog = false
    }


    dateFormat(data: string) {
        return data ? moment(data).format('DD-MM-YYYY HH:mm') : null
    }

    openEdit(id: string) {
        this.routeTo.navigate([`/asset-update`], { queryParams: { id } })
    }

    goToCreate() {
        this.routeTo.navigate(['/asset-create'])
    }

    goToWriteOff() {
        this.routeTo.navigate([`write-off`], { queryParams: { id: this.handleId }})
    }

    qrCodeDialog: boolean = false
    qrCodeString: string = ''
    qrCodeDetails: { label: string; value: string }[] = []

    openQrCodeDialog(data: any) {
        this.qrCodeDialog = true

        const qrCodeString = `${data.assetCode}|${data.assetName}|${this.dateFormat(data.purchaseDate)}|${data.assettype.typeCode}|${data.assettype.typeName}|${data.location.placeCode}|${data.location.placeName}|${data.department.deptCode}|${data.department.deptName}`
        this.qrCodeString = qrCodeString

        this.qrCodeDetails = [
            { label: 'Asset Code', value: data.assetCode ?? '' },
            { label: 'Asset Name', value: data.assetName ?? '' },
            { label: 'Purchase Date', value: this.dateFormat(data.purchaseDate) },
            { label: 'Type Code', value: data.assettype?.typeCode ?? '' },
            { label: 'Type Name', value: data.assettype?.typeName ?? '' },
            { label: 'Location Code', value: data.location?.placeCode ?? '' },
            { label: 'Location Name', value: data.location?.placeName ?? '' },
            { label: 'Department Code', value: data.department?.deptCode ?? '' },
            { label: 'Department Name', value: data.department?.deptName ?? '' },
        ]
    }

    openQrCodeDialogClose(event: any) {
        this.qrCodeDialog = false
    }

    repairRecordDialog: boolean = false
    handleData: any = {}

    openRepairRecordDialog(data: any) {
        this.repairRecordDialog = true
        this.handleId = data._id
    }

    excelFileSetting: any = {
        code: ''
    }

    dbFieldList: string[] = []
    excelFieldList: string[] = []
    async preLoadExcelSetting() {
        const res = await getApiWithAuth(`/sys/excel-field-match/code/${this.excelFileSetting.code}`)
        this.dbFieldList = res.fieldLists.map((item: any) => item.dbFieldName)
        this.excelFieldList = res.fieldLists.map((item: any) => item.excelFieldName)
    }

 /* new filter field */
    assetTypeTotal: number = 0
    assetTypes: any = []
    assetTypeOptions: ListOption[] = [];
    assetTypeSearchForm: any = {
        typeCode: '',
        typeName: '',
        page: 1,
        limit: 10
    }
    loadAssetTypeLists = async (
        url: string,
        body: Record<string, unknown>,
     ): Promise<ListOption[]> => {
        const payload = {
          ...this.assetTypeSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload);
        
            this.assetTypes = res ?? [];
            this.assetTypeTotal = res.length ?? 0;
        
            this.assetTypeOptions = this.assetTypes.map((a: any) => ({
                value: a._id,
                label: `${a.typeCode}`,
            }));
    
          return this.assetTypeOptions;
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }

    // Department data
    deptTotal: number = 0
    depts: any = []
    deptOptions: ListOption[] = [];
    deptSearchForm: any = {
        deptCode: '',
        deptName: '',
        page: 1,
        limit: 10
    }
    loadDeptLists = async (
        url: string,
        body: Record<string, unknown>,
    ): Promise<ListOption[]> => {
        const payload = {
          ...this.deptSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload)
        
            this.depts = res ?? []
            this.deptTotal = res.length ?? 0
        
            this.deptOptions = this.depts.map((a: any) => ({
                value: a._id,
                label: `${a.deptCode}`,
            }));
        
            return this.deptOptions
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }

    // Location data
    placeTotal: number = 0
    places: any = []
    placeOptions: ListOption[] = [];
    placeSearchForm: any = {
        placeCode: '',
        placeName: '',
        page: 1,
        limit: 10
    }
    loadPlaceLists = async (
        url: string,
        body: Record<string, unknown>,
    ): Promise<ListOption[]> => {
        const payload = {
          ...this.placeSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload);
        
            this.places = res ?? [];
            this.placeTotal = res.length ?? 0;
        
            this.placeOptions = this.places.map((a: any) => ({
                value: a._id,
                label: `${a.placeCode}`,
            }))
    
            return this.placeOptions
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }
}
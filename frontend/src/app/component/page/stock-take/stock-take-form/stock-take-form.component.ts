import { Component, OnInit } from '@angular/core'
import { NzTableModule } from 'ng-zorro-antd/table'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzFormModule } from 'ng-zorro-antd/form'
import moment from 'moment'
// import { RoleForm } from './interface'
import { NzMessageService } from 'ng-zorro-antd/message'
import { NzPaginationModule } from 'ng-zorro-antd/pagination'
import { NzCheckboxModule } from 'ng-zorro-antd/checkbox'
import { NzSelectModule } from 'ng-zorro-antd/select'
import { FormsModule } from '@angular/forms'
import { CommonModule } from '@angular/common'
import { ActivatedRoute, Router } from '@angular/router'
import { StockTakeFormEdit, StockTakeItemFromDto } from './interface'
import { getApiWithAuth, postApiWithAuth } from '../../../../../tool/httpRequest-auth'
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker'
import { MatButtonModule } from '@angular/material/button'
import { MatIconModule } from '@angular/material/icon'
import { UserStoreService } from '../../../../../state/user.service'
import { findMenuItem } from '../../../tool-function'
import { Subscription } from 'rxjs'
import { FilterListApiSmall, ListOption } from '../../../components/filter-list-small/filter-list.component'
import { FilterListApi } from '../../../components/filter-list/filter-list.component';

@Component({
    standalone: true,
    imports: [
    NzSelectModule,
    NzCheckboxModule,
    CommonModule,
    NzFormModule,
    NzButtonModule,
    FormsModule,
    NzModalModule,
    NzTableModule,
    NzInputModule,
    NzPaginationModule,
    FormsModule,
    NzDatePickerModule,
    MatIconModule,
    MatButtonModule,
    FilterListApi
],
    templateUrl: './stock-take-form.component.html',
    styleUrl: './stock-take-form.component.css',
})
export class StockTakeFormComponent implements OnInit {
    private rightSubscription: Subscription
    private userRightSubscription: Subscription
    constructor(
        private route: ActivatedRoute, 
        private routeTo: Router,
        private message: NzMessageService,
        private userStoreService: UserStoreService
    ) {
        this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Stock Take', 'stock-takes')
            this.userRightInside = {
                read: answer?.read ?? false,
                write: answer?.write ?? false,
                update: answer?.update ?? false,
                delete: answer?.delete ?? false,
                upload: answer?.upload ?? false
                 // keep default value
            }
        })

        this.userRightSubscription = this.userStoreService.user$.subscribe((data: any) => {
            this.superAdmin = data.superAdmin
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

    userRightInside: any = {
        read: false,
        write: false,
        update: false,
        delete: false,
        upload: false
    }

    theId: any = ''

    editForm: StockTakeFormEdit = {
        actionName: '',
        actionPlaceId: '',
        remark: '',
        stockTakeItems: [],
        createdTime: '',
        finishTime: '',
        createBy: '',
        _id: '',
        status: 0
      }

    itemForm: StockTakeItemFromDto = {
        stockTakeId: '',
        assetId: '',
        assetCode: '',
        assetName: '',
        placeId: '',
        status: '',
        remark: ''
    }

    ngOnInit() {
        this.route.queryParams.subscribe((x: any) => {
            if (x.id) {
                this.theId = x.id
                this.getOne()
            }
        })
    }

    async getOne() {
        const res = await getApiWithAuth(`/asset/stock-take/one/${ this.theId}`)    
        if (res.error) {
            this.message.error(res.error)
        } else {
            this.editForm = res
            this.editForm.createdTime = res.createdTime.split('T')[0]
        }
    }

    async updateForm() {
        const res = await postApiWithAuth('/asset/stock-take/update-form', this.editForm)
        if (res.finished) {
            this.message.success(res.message)
        } else {
            this.message.error(res.error)
        }
    }

    async assetCodeChanged(event: any) {
        if (event) {
            const data = await getApiWithAuth(`/asset/asset-list/code/${event}`)
            this.itemForm.assetId = data._id
            this.itemForm.assetCode = data.assetCode
            this.itemForm.assetName = data.assetName
            this.itemForm.placeId = data.placeId
            this.placeCheckStatus(data.placeId)
        }
    }


    placeCheckStatus(placeIdRecord: string) {
        if (placeIdRecord === this.editForm.actionPlaceId) {
            this.itemForm.status = 'Exist'
        } else {
            this.itemForm.status = 'Wrong Location'
        }

    }

    async submitItem() {
        const finalData = {
            stockTakeId: this.editForm._id,
            assetId: this.itemForm.assetId,
            assetCode: this.itemForm.assetCode,
            placeId: this.itemForm.placeId,
            status: this.itemForm.status,
            remark: this.itemForm.remark
        }

        const res = await postApiWithAuth('/asset/stock-take/item-submit', finalData)

        if (res._id) {
            this.message.success('Added!')
            this.getOne()
        } else {
            this.message.error('Ooops! something wrong! Please try again!')
        }
    }

    dateFormat(data: string) {
        return data ? moment(data).format('DD-MM-YYYY HH:mm') : null
    }

    backToList() {
        this.routeTo.navigate([`/stock-takes`])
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
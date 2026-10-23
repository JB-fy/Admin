<!-------- 使用示例 开始-------->
<!-- accept示例：image/*; video/*; audio/*; text/*; application/*; .png,.xls,.pdf,.apk,.ipa等 -->
<!-- <my-upload v-model="saveForm.data.avatar" accept="image/*" :multiple="true" />

<my-upload v-model="saveForm.data.avatar" :scene="指定上传场景" accept="video/*" size="small" />

直接手动上传文件到指定接口
    <my-upload :ref="(el: any) => saveForm.uploadRef = el" :action="t('config.VITE_HTTP_API_PREFIX') + '接口地址'" :data="接口参数" name="接口字段名" :auto-upload="false" />
提交按钮执行
    await saveForm.uploadRef.submit(接口参数-比组件data优先级高, true, false) -->
<!-------- 使用示例 结束-------->
<script setup lang="tsx">
import type { UploadRequestHandler, UploadRequestOptions } from 'element-plus'
import type { AxiosRequestConfig } from 'axios'
import axios from 'axios'
import { S3Client } from '@aws-sdk/client-s3'
import { Upload } from '@aws-sdk/lib-storage'
import clipboard3 from 'vue-clipboard3'

const { toClipboard } = clipboard3()
const { t } = useI18n()

defineOptions({ inheritAttrs: false })
const attrs = useAttrs()
const slots = useSlots()
const emits = defineEmits(['update:modelValue', 'change'])
const props = defineProps({
    modelValue: {
        //单选传字符串，多选传数组
        type: [String, Array],
    },
    scene: {
        // 上传场景
        type: String,
    },
    maxSize: {
        //需要限制文件大小时使用，单位：字节。示例：100 * 1024 * 1024
        type: Number,
        default: 0,
    },
    acceptType: {
        //需要严格限制文件格式时使用。示例：['image/png','image/jpg','image/jpeg','image/gif']
        type: Array,
        default: () => [],
    },
    size: {
        //尺寸。注意：只在listType=picture-card时有效
        type: String,
        validator: (value: string) => (value ? ['default', 'small'].includes(value) : true),
    },
    showType: {
        //显示类型，默认根据文件后缀显示，也可传值强制显示特定类型。注意：只在listType=picture-card时有效
        type: String,
        validator: (value: string /* , props */) => (value ? ['image', 'video', 'audio', 'text', 'application'].includes(value) : true),
    },
})
const showTypeMap: { [propName: string]: string } = {
    '.xbm': 'image',
    '.tif': 'image',
    '.jfif': 'image',
    '.pjp': 'image',
    '.apng': 'image',
    '.pjpeg': 'image',
    '.avif': 'image',
    '.ico': 'image',
    '.tiff': 'image',
    '.gif': 'image',
    '.svg': 'image',
    '.bmp': 'image',
    '.png': 'image',
    '.jpeg': 'image',
    '.svgz': 'image',
    '.jpg': 'image',
    '.webp': 'image',

    '.ogm': 'video',
    '.wmv': 'video',
    '.mpg': 'video',
    '.webm': 'video',
    '.ogv': 'video',
    '.mov': 'video',
    '.asx': 'video',
    '.mpeg': 'video',
    '.mp4': 'video',
    '.m4v': 'video',
    '.avi': 'video',

    '.opus': 'audio',
    '.flac': 'audio',
    '.weba': 'audio',
    '.wav': 'audio',
    '.ogg': 'audio',
    '.m4a': 'audio',
    '.oga': 'audio',
    '.mid': 'audio',
    '.mp3': 'audio',
    '.aiff': 'audio',
    '.wma': 'audio',
    '.au': 'audio',
    // '.webm': 'audio',

    '.zip': 'application',
    '.crt': 'application',
    '.docx': 'application',
    '.xlsx': 'application',
    '.ppt': 'application',
    '.xul': 'application',
    '.apk': 'application',
    '.ipa': 'application',
    '.tar': 'application',
    '.ai': 'application',
    '.ps': 'application',
    '.rss': 'application',
    '.p7s': 'application',
    '.woff': 'application',
    '.p7z': 'application',
    '.p7c': 'application',
    '.pptx': 'application',
    '.pdf': 'application',
    '.exe': 'application',
    '.rtf': 'application',
    '.bin': 'application',
    '.p7m': 'application',
    '.swf': 'application',
    '.xhtm': 'application',
    '.dot': 'application',
    '.swl': 'application',
    '.doc': 'application',
    '.xls': 'application',
    '.json': 'application',
    '.m3u8': 'application',
    '.epub': 'application',
    '.gz': 'application',
    '.com': 'application',
    '.rdf': 'application',
    '.cer': 'application',
    '.xhtml': 'application',
    '.tgz': 'application',
    '.xht': 'application',
    '.eps': 'application',
    '.crx': 'application',
    '.wasm': 'application',
    // '.js': 'application',

    '.xbl': 'text',
    '.xsl': 'text',
    '.text': 'text',
    '.xslt': 'text',
    '.txt': 'text',
    '.ehtml': 'text',
    '.sh': 'text',
    '.html': 'text',
    '.ics': 'text',
    '.mjs': 'text',
    '.js': 'text',
    '.shtml': 'text',
    '.xml': 'text',
    '.csv': 'text',
    '.css': 'text',
    '.shtm': 'text',
    '.htm': 'text',
}

const upload = reactive({
    ref: null as any,
    value: ((): any => {
        if (attrs.multiple) {
            return props.modelValue ? [...(props.modelValue as string[])] : []
        }
        return props.modelValue
    })(),
    /* //这个方式动画效果不好，但可以动态刷新组件（即组件外部改变modelValue时，会刷新）。待处理bug：多文件上传时，onSuccess内执行emits('update:modelValue', upload.value)会触发get，导致第二个文件上传被中断
    fileList: computed({
        get: () => {
            if (!props.modelValue) {
                return []
            }
            let valList = props.modelValue
            if (!attrs.multiple) {
                valList = [props.modelValue]
            }
            return (valList as string[]).map((item) => ({ name: item.slice(item.lastIndexOf('/') + 1), url: item }))
        },
        set: (val) => {
        }
    }), */
    //这个方式动画效果好，但不能动态刷新组件（即组件外部改变modelValue时，不会刷新）。处理方法：在组件使用的地方设置key来刷新
    fileList: (() => {
        if (!props.modelValue) {
            return []
        }
        let valList = props.modelValue
        if (!attrs.multiple) {
            valList = [props.modelValue]
        }
        return (valList as string[]).map((item) => ({ name: item.slice(item.lastIndexOf('/') + 1), url: item }))
    })(),
    class: computed((): string => {
        let classStr = 'upload-container'
        props.size == 'small' && (classStr += ' small')
        if (attrs.multiple) {
            attrs.limit && attrs.limit == upload.fileList.length && (classStr += ' hide')
        } else {
            upload.fileList.length && (classStr += ' hide')
        }
        return classStr
    }),
    tokenInfo: {} as { [propName: string]: any }, //缓存的token信息。示例：{ host: "https://xxxxx.com", dir: "common/20221231/", expire: 1672471578, type: 0, http: {...}, sts: {...} }
    httpRequest: (attrs['http-request'] ?? attrs.httpRequest) as UploadRequestHandler | undefined,
    init: async () => {
        if (attrs.action) {
            return
        }
        upload.httpRequest = async (option: UploadRequestOptions) => {
            let fileSuffix = option.file.name.slice(option.file.name.lastIndexOf('.'))
            const tokenInfo = await upload.api.getTokenInfo(fileSuffix)
            // await new Promise((resolve) => setTimeout(resolve, randomInt(0, 3000)))
            let fileName = tokenInfo.name
            if (!fileName) {
                fileName = option.file.uid.toString(36) + '_' + randomInt(10000000, 99999999).toString(36) + fileSuffix
                /* //https才能调用
                if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
                    fileName = crypto.randomUUID() + fileSuffix
                } */
            }
            fileName = tokenInfo.dir + fileName
            let resData: { [propName: string]: any } = {}
            switch (tokenInfo?.type) {
                case 10:
                    const uploader = new Upload({
                        client: new S3Client({
                            endpoint: tokenInfo.sts.endpoint,
                            region: tokenInfo.sts.region,
                            credentials: { accessKeyId: tokenInfo.sts.access_id, secretAccessKey: tokenInfo.sts.access_secret, sessionToken: tokenInfo.sts.access_token },
                            forcePathStyle: true,
                        }),
                        params: { Bucket: tokenInfo.sts.bucket, Key: fileName, Body: option.file },
                    })
                    uploader.on('httpUploadProgress', (p: any) => option.onProgress({ percent: Math.round((p.loaded / p.total) * 100) } as any))
                    const result = await uploader.done()
                    resData = { code: 0, msg: t('common.success'), data: { url: result.Location } }
                    break
                default:
                    let data: any = option.file
                    if (tokenInfo.http?.path_key || (tokenInfo.http?.data && Object.keys(tokenInfo.http?.data).length)) {
                        data = new FormData()
                        if (tokenInfo.http?.path_key) {
                            data.append(tokenInfo.http?.path_key, fileName)
                        }
                        Object.entries(tokenInfo.http.data as { [propName: string]: any }).forEach(([key, value]) => (Array.isArray(value) ? value.forEach((v) => data.append(key, v)) : data.append(key, value)))
                        data.append(tokenInfo.http?.file_key ?? 'file', option.file, option.file.name)
                    }
                    const res = await axios.request({
                        url: tokenInfo.http.url,
                        method: tokenInfo.http.method,
                        headers: tokenInfo.http.headers,
                        data: data,
                        onUploadProgress: (p: any) => option.onProgress({ percent: Math.round((p.loaded / p.total) * 100) } as any),
                    })
                    if (tokenInfo.http?.is_notify) {
                        resData = res.data
                    } else {
                        resData = { code: 0, msg: t('common.success'), data: { url: tokenInfo.host + '/' + fileName } }
                    }
            }
            option.onSuccess(resData)
            return resData
        }
    },
    api: {
        code: t('config.VITE_HTTP_API_PREFIX') + '/upload/token',
        data: { scene: props.scene },
        tokenInfo: {} as { [propName: string]: any },
        tokenInfoPromise: undefined as Promise<{ [propName: string]: any }> | undefined,
        getTokenInfo: async (fileSuffix: string = ''): Promise<{ [propName: string]: any }> => {
            if (upload.api.tokenInfo.name) {
                const res = await request(upload.api.code, { suffix: fileSuffix, ...upload.api.data })
                return res.data
            }
            if (upload.api.tokenInfo && Object.keys(upload.api.tokenInfo).length && upload.api.tokenInfo.expire * 1000 - new Date().getTime() - 10 * 1000 > 0) {
                return upload.api.tokenInfo
            }
            if (upload.api.tokenInfoPromise) {
                return upload.api.tokenInfoPromise.then(async (tokenInfo) => {
                    if (tokenInfo.name) {
                        const res = await request(upload.api.code, { suffix: fileSuffix, ...upload.api.data })
                        return res.data
                    }
                    return tokenInfo
                })
            }
            upload.api.tokenInfoPromise = request(upload.api.code, { suffix: fileSuffix, ...upload.api.data })
                .then((res) => {
                    upload.api.tokenInfo = res.data
                    return res.data
                })
                .finally(() => {
                    upload.api.tokenInfoPromise = undefined
                })
            return upload.api.tokenInfoPromise
        },
    },
    beforeUpload: async (rawFile: any) => {
        if (props.acceptType.length > 0 && !props.acceptType.includes(rawFile.type)) {
            ElMessage.error(t('common.tip.notAcceptFileType'))
            return false
        }
        if (props.maxSize > 0 && props.maxSize < rawFile.size / 1024 / 1024) {
            ElMessage.error(t('common.tip.notWithinFileSize'))
            return false
        }
    },
    onPreview: (file: any) => {
        imageViewer.initialIndex = imageViewer.urlList.indexOf(file.url)
        imageViewer.visible = true
    },
    onRemove: (file: any) => {
        if (attrs.action) {
            return
        }
        if (attrs.multiple) {
            upload.value.splice(upload.value.indexOf(upload.getUrl(file)), 1)
        } else {
            upload.value = ''
        }
        emits('update:modelValue', upload.value)
        emits('change')
    },
    onSuccess: (res: any, file: any, fileList: any) => {
        if (attrs.action) {
            if (res.code !== 0) {
                ElMessage.error(t('common.tip.uploadFail') + '(' + (res.msg ?? res) + ')')
                return
            }
            return
        }
        if (res.code !== 0) {
            ElMessage.error(t('common.tip.uploadFail') + '(' + (res.msg ?? res) + ')')
            fileList.splice(fileList.indexOf(file), 1)
            return
        }
        if (attrs.multiple) {
            upload.value.push(res.data.url)
        } else {
            upload.value = res.data.url
            upload.fileList = [file]
        }
        emits('update:modelValue', upload.value)
        emits('change')
    },
    onError: (err: Error /* , file: any, fileList: any */) => ElMessage.error(t('common.tip.uploadFail') + '(' + err.message + ')'),
    getUrl: (file: any): string => file?.response?.data?.url ?? file.url,
    copyUrl: (file: any) =>
        toClipboard(upload.getUrl(file))
            .then(() => ElMessage.success(t('common.copy') + t('common.success')))
            .catch((err) => ElMessage.error(t('common.copy') + t('common.fail') + ':' + err.message)),
    download: (file: any) => window.open(upload.getUrl(file)),
    showType: (file: any): string => {
        if (props.showType) {
            return props.showType
        }
        if (attrs.accept && (attrs.accept as string).includes('/')) {
            return (attrs.accept as string).split('/')[0]
        }
        if (file.raw && file.raw.type.includes('/')) {
            return file.raw.type.split('/')[0]
        }
        let url = upload.getUrl(file)
        let fileSuffix = url.slice(0, url.lastIndexOf('?'))
        fileSuffix = fileSuffix.slice(fileSuffix.lastIndexOf('.'))
        return showTypeMap[fileSuffix] ?? 'text'
    },
})

const imageViewer = reactive({
    urlList: computed((): string[] => upload.fileList.filter((item) => upload.showType(item) == 'image').map((item) => item.url)),
    initialIndex: 0,
    visible: false,
    close: () => (imageViewer.visible = false),
})

upload.init() //初始化

/* const exposedMethods = {} as { [propName: string]: any }
Object.keys(upload.ref).forEach(key => {
    if (typeof upload.ref[key] === 'function') {
    exposedMethods[key] = () => upload.ref[key]()
    }
})
defineExpose(exposedMethods) */
defineExpose({
    isExistFile: computed(() => (upload.fileList.length == 0 ? false : true)),
    submit: async (apiCode: string = '', data: { [propName: string]: any } = {}, isSuccessTip: boolean = false, isErrorHandle: boolean = true, config: AxiosRequestConfig = {}) => {
        if (!attrs.action || (attrs['auto-upload'] ?? attrs.autoUpload ?? true)) {
            return
        }
        switch (upload.fileList.length) {
            case 0: //文件非必填时，直接请求
                await request(apiCode ? apiCode : (attrs.action as string), { ...(attrs.data as { [propName: string]: any }), ...data }, isSuccessTip, isErrorHandle, {
                    method: (attrs.method as string) ?? 'post',
                    headers: attrs.headers as { [propName: string]: any },
                    ...config,
                }) //文件非必填时，直接请求
                return
            case 1: // 只有一个文件手动提交时，这样才能让提交按钮实现loading状态(原因:upload.ref.submit()会立即返回结果)
                return new Promise((resolve, reject) => {
                    upload.httpRequest = async (option: UploadRequestOptions) => {
                        const formData = new FormData()
                        Object.entries({ ...option.data, ...data }).forEach(([key, value]) => (Array.isArray(value) ? value.forEach((v) => formData.append(key, v)) : formData.append(key, value)))
                        formData.append(option.filename, option.file, option.file.name)
                        try {
                            const res = await request(apiCode ? apiCode : (attrs.action as string), formData, isSuccessTip, isErrorHandle, {
                                method: (attrs.method as string) ?? 'post',
                                headers: attrs.headers as { [propName: string]: any },
                                onUploadProgress: (p: any) => option.onProgress({ percent: Math.round((p.loaded / p.total) * 100) } as any),
                                ...config,
                            })
                            resolve(res)
                            return res
                        } catch (error) {
                            reject(error)
                            throw error
                        }
                    }
                    upload.ref.submit()
                })
            default:
                upload.ref.submit()
                return
        }
    },
})
</script>

<template>
    <div>
        <el-upload
            v-if="['text' , 'picture'].includes(($attrs['list-type'] ?? $attrs.listType) as string)"
            :ref="(el: any) => upload.ref = el"
            v-model:file-list="upload.fileList"
            :before-upload="upload.beforeUpload"
            :on-success="upload.onSuccess"
            :on-error="upload.onError"
            :on-remove="upload.onRemove"
            :on-preview="upload.onPreview"
            v-bind="$attrs"
            :http-request="upload.httpRequest"
        >
            <template #default>
                <slot v-if="slots.default" name="default"></slot>
                <el-button v-else type="primary">{{ t('common.upload') }}</el-button>
            </template>
            <template v-if="slots.trigger" #trigger>
                <slot name="trigger"></slot>
            </template>
            <template v-if="slots.tip" #tip>
                <slot name="tip"></slot>
            </template>
            <template v-if="slots.file" #file="{ file }">
                <slot name="file" :file="file"></slot>
            </template>
        </el-upload>
        <el-upload
            v-else
            :ref="(el: any) => upload.ref = el"
            v-model:file-list="upload.fileList"
            :before-upload="upload.beforeUpload"
            :on-success="upload.onSuccess"
            :on-error="upload.onError"
            :on-remove="upload.onRemove"
            :on-preview="upload.onPreview"
            v-bind="$attrs"
            :http-request="upload.httpRequest"
            list-type="picture-card"
            :drag="true"
            :class="upload.class"
        >
            <template #default>
                <slot v-if="slots.default" name="default"></slot>
                <template v-else>
                    <el-icon class="el-icon--upload"><autoicon-ep-upload-filled /></el-icon>
                    <div v-if="size != 'small'" class="el-upload__text" v-html="t('common.tip.uploadOrDrop')"></div>
                </template>
            </template>
            <template v-if="slots.trigger" #trigger>
                <slot name="trigger"></slot>
            </template>
            <template v-if="slots.tip" #tip>
                <slot name="tip"></slot>
            </template>
            <template #file="{ file }">
                <slot v-if="slots.file" name="file" :file="file"></slot>
                <template v-else>
                    <template v-if="['uploading'].includes(file.status)">
                        <el-progress v-if="size == 'small'" type="circle" :percentage="file.percentage" :stroke-width="3" :width="45" />
                        <el-progress v-else type="circle" :percentage="file.percentage" />
                    </template>
                    <template v-else>
                        <template v-if="upload.showType(file) == 'image'">
                            <img class="el-upload-list__item-thumbnail" :src="file.url" />
                        </template>
                        <template v-else-if="upload.showType(file) == 'video'">
                            <el-icon v-if="size == 'small'" :size="38" style="width: 100%; position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%)"><autoicon-ep-film /></el-icon>
                            <video v-else class="el-upload-list__item-thumbnail" preload="none" :controls="true" :src="file.url" />
                        </template>
                        <template v-else-if="upload.showType(file) == 'audio'">
                            <el-icon v-if="size == 'small'" :size="38" style="width: 100%; position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%)"><autoicon-ep-mic /></el-icon>
                            <audio v-else preload="none" :controls="true" :src="file.url" style="width: 100%; height: 40px; position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%)" />
                        </template>
                        <template v-else-if="upload.showType(file) == 'application'">
                            <el-icon :size="size == 'small' ? 38 : 100" style="width: 100%; position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%)"><autoicon-ep-box /></el-icon>
                        </template>
                        <template v-else>
                            <el-icon :size="size == 'small' ? 38 : 100" style="width: 100%; position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%)"><autoicon-ep-document /></el-icon>
                        </template>

                        <template v-if="size == 'small'">
                            <span class="el-upload-list__item-actions">
                                <span v-if="file?.response === undefined" @click="upload.download(file)"><autoicon-ep-download /></span>
                                <span v-if="!$attrs.action" @click="upload.copyUrl(file)"><autoicon-ep-document-copy /></span>
                            </span>
                            <el-icon v-if="!$attrs.disabled" class="el-icon--close" @click="upload.ref.handleRemove(file)"><autoicon-ep-close /></el-icon>
                        </template>
                        <template v-else>
                            <label class="el-upload-list__item-status-label">
                                <el-icon class="el-icon--check"><autoicon-ep-check /></el-icon>
                            </label>

                            <template v-if="['video', 'audio'].includes(upload.showType(file))">
                                <el-icon v-if="!$attrs.disabled" class="el-icon--close" @click="upload.ref.handleRemove(file)"><autoicon-ep-close /></el-icon>
                            </template>
                            <span v-else class="el-upload-list__item-actions">
                                <span v-if="upload.showType(file) == 'image'" @click="upload.onPreview(file)"><autoicon-ep-zoom-in /></span>
                                <!-- 刚上传的文件没必要给下载按钮 -->
                                <span v-else-if="file?.response === undefined" @click="upload.download(file)"><autoicon-ep-download /></span>
                                <span v-if="!$attrs.action" @click="upload.copyUrl(file)"><autoicon-ep-document-copy /></span>
                                <span v-if="!$attrs.disabled" @click="upload.ref.handleRemove(file)"><autoicon-ep-delete /></span>
                            </span>
                        </template>
                    </template>
                </template>
            </template>
        </el-upload>

        <el-image-viewer v-if="imageViewer.visible" :url-list="imageViewer.urlList" :initial-index="imageViewer.initialIndex" :hide-on-click-modal="true" @close="imageViewer.close" />
    </div>
</template>

<style scoped>
.upload-container :deep(.el-upload .el-upload-dragger) {
    border: none;
    height: 100%;
    padding: 0;
}

.upload-container.hide :deep(.el-upload) {
    display: none;
}

.upload-container :deep(.el-upload-list__item .el-icon--close) {
    background-color: var(--el-color-danger);
    border-radius: 50%;
    top: 5px;
    transform: translateY(0);
}

.upload-container :deep(.el-upload-list__item:hover .el-icon--close) {
    display: inline-flex;
}

.upload-container.small {
    --my-upload-container-small-wg: 50px;
}

.upload-container.small :deep(.el-upload) {
    width: var(--my-upload-container-small-wg);
    height: var(--my-upload-container-small-wg);
}

.upload-container.small :deep(.el-upload-dragger) {
    height: 100%;
}

.upload-container.small :deep(.el-upload-dragger .el-icon--upload) {
    font-size: 38px;
    margin-bottom: 0;
}

.upload-container.small :deep(.el-upload-list__item) {
    width: var(--my-upload-container-small-wg);
    height: var(--my-upload-container-small-wg);
}

.upload-container.small :deep(.el-upload-list__item:hover) {
    overflow: visible;
}

.upload-container.small :deep(.el-upload-list__item:hover .el-icon--close) {
    top: -7px;
    right: -7px;
}

.upload-container.small :deep(.el-progress) {
    width: auto;
}

.upload-container.small :deep(.el-progress__text) {
    min-width: auto;
    font-size: 12px !important;
}

.upload-container.small :deep(.el-upload-list__item-actions span) {
    width: 20px;
    height: 20px;
}

.upload-container.small :deep(.el-upload-list__item-actions span + span) {
    margin-left: 5px;
}
</style>

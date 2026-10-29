<!-------- 使用示例 开始-------->
<!-- <my-editor v-model="saveForm.data.content" />

<my-editor v-model="saveForm.data.content" :scene="指定上传场景" :init="{width: '375px'}" :disabled="true" /> -->
<!-------- 使用示例 结束-------->
<script setup lang="tsx">
import axios from 'axios'
import { S3Client } from '@aws-sdk/client-s3'
import { Upload } from '@aws-sdk/lib-storage'
import editor from '@tinymce/tinymce-vue'

const { t } = useI18n()
const languageStore = useLanguageStore()
defineOptions({ inheritAttrs: false })
const model = defineModel()
const props = defineProps({
    scene: {
        // 上传场景
        type: String,
    },
})

const myEditor = reactive({
    init: {
        width: '100%',
        // height: 'auto',
        min_height: 500,
        language: languageStore.tinymceLocale,
        plugins: 'lists link image table code wordcount fullscreen help', //autoresize
        toolbar: 'undo redo | styles formatselect | bold italic | alignleft aligncenter alignright outdent indent bullist numlist | image fullscreen help',
        branding: false, // 右下角Tiny技术支持信息是否显示
        images_upload_handler: (blobInfo: any) => {
            return new Promise(async (resolve, reject) => {
                try {
                    let fileSuffix = blobInfo.filename().slice(blobInfo.filename().lastIndexOf('.'))
                    const tokenInfo = await myEditor.api.getTokenInfo(fileSuffix)
                    // await new Promise((resolve) => setTimeout(resolve, randomInt(0, 3000)))
                    let fileName = tokenInfo.name
                    if (!fileName) {
                        fileName = blobInfo.id().toString(36) + '_' + randomInt(10000000, 99999999).toString(36) + fileSuffix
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
                                params: { Bucket: tokenInfo.sts.bucket, Key: fileName, Body: blobInfo.blob() },
                            })
                            // uploader.on('httpUploadProgress', (p: any) => option.onProgress({ percent: Math.round((p.loaded / p.total) * 100) } as any))
                            const result = await uploader.done()
                            resData = { code: 0, msg: t('common.success'), data: { url: result.Location } }
                            break
                        default:
                            let data: any = blobInfo.blob()
                            if (tokenInfo.http?.path_key || (tokenInfo.http?.data && Object.keys(tokenInfo.http?.data).length)) {
                                data = new FormData()
                                if (tokenInfo.http?.path_key) {
                                    data.append(tokenInfo.http?.path_key, fileName)
                                }
                                Object.entries(tokenInfo.http.data as { [propName: string]: any }).forEach(([key, value]) => (Array.isArray(value) ? value.forEach((v) => data.append(key, v)) : data.append(key, value)))
                                data.append(tokenInfo.http?.file_key ?? 'file', blobInfo.blob(), blobInfo.filename())
                            }
                            const res = await axios.request({
                                url: tokenInfo.http.url,
                                method: tokenInfo.http.method,
                                headers: tokenInfo.http.headers,
                                data: data,
                                // onUploadProgress: (p: any) => option.onProgress({ percent: Math.round((p.loaded / p.total) * 100) } as any),
                            })
                            if (tokenInfo.http?.is_notify) {
                                resData = res.data
                            } else {
                                resData = { code: 0, msg: t('common.success'), data: { url: tokenInfo.host + '/' + fileName } }
                            }
                    }
                    if (resData.code !== 0) {
                        reject(resData.msg ?? t('common.tip.uploadFail'))
                        return
                    }
                    resolve(resData.data.url)
                } catch (error) {
                    reject(error)
                }
            })
        },
        /* file_picker_callback: (callback: any, value: any, meta: any) => {
            console.log(callback)
            console.log(value)
            console.log(meta)
        } */
    },
    tokenInfo: {} as { [propName: string]: any }, //缓存的token信息。示例：{ host: "https://xxxxx.com", dir: "common/20221231/", expire: 1672471578, type: 0, http: {...}, sts: {...} }
    api: {
        code: t('config.VITE_HTTP_API_PREFIX') + '/upload/token',
        data: { scene: props.scene },
        tokenInfo: {} as { [propName: string]: any },
        tokenInfoPromise: undefined as Promise<{ [propName: string]: any }> | undefined,
        getTokenInfo: async (fileSuffix: string = ''): Promise<{ [propName: string]: any }> => {
            if (myEditor.api.tokenInfo.name) {
                const res = await request(myEditor.api.code, { suffix: fileSuffix, ...myEditor.api.data })
                return res.data
            }
            if (myEditor.api.tokenInfo && Object.keys(myEditor.api.tokenInfo).length && myEditor.api.tokenInfo.expire * 1000 - new Date().getTime() - 10 * 1000 > 0) {
                return myEditor.api.tokenInfo
            }
            if (myEditor.api.tokenInfoPromise) {
                return myEditor.api.tokenInfoPromise.then(async (tokenInfo) => {
                    if (tokenInfo.name) {
                        const res = await request(myEditor.api.code, { suffix: fileSuffix, ...myEditor.api.data })
                        return res.data
                    }
                    return tokenInfo
                })
            }
            myEditor.api.tokenInfoPromise = request(myEditor.api.code, { suffix: fileSuffix, ...myEditor.api.data })
                .then((res) => {
                    myEditor.api.tokenInfo = res.data
                    return res.data
                })
                .finally(() => {
                    myEditor.api.tokenInfoPromise = undefined
                })
            return myEditor.api.tokenInfoPromise
        },
    },
})
</script>

<template>
    <editor v-model="model" v-bind="$attrs" :init="{ ...myEditor.init, ...($attrs.init ?? {}) }" />
</template>

<!-- <style scoped> -->
<style>
.tox.tox-silver-sink.tox-tinymce-aux {
    z-index: 10000 !important;
}
</style>

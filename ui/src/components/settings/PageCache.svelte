<script>
    import { slide } from "svelte/transition";
    import Field from "@/components/base/Field.svelte";
    import ObjectSelect from "@/components/base/ObjectSelect.svelte";
    import PageWrapper from "@/components/base/PageWrapper.svelte";
    import RedactedPasswordInput from "@/components/base/RedactedPasswordInput.svelte";
    import SettingsSidebar from "@/components/settings/SettingsSidebar.svelte";
    import { pageTitle } from "@/stores/app";
    import { setErrors } from "@/stores/errors";
    import { addSuccessToast, removeAllToasts } from "@/stores/toasts";
    import ApiClient from "@/utils/ApiClient";
    import CommonHelper from "@/utils/CommonHelper";

    $pageTitle = "Cache";

    const providerOptions = [
        { label: "Redis", value: "redis" },
        { label: "Valkey", value: "valkey" },
    ];

    const defaultCacheConfig = {
        enabled: false,
        provider: providerOptions[0].value,
        host: "",
        port: 6379,
        username: "",
        password: undefined,
        database: 0,
        useTLS: false,
    };

    let originalFormSettings = {};
    let formSettings = {};
    let isLoading = false;
    let isSaving = false;
    let maskPassword = false;
    let hasPersistedPassword = false;

    $: initialHash = JSON.stringify(originalFormSettings);
    $: hasChanges = initialHash != JSON.stringify(formSettings);

    loadSettings();

    async function loadSettings() {
        isLoading = true;

        try {
            const settings = (await ApiClient.settings.getAll()) || {};
            init(settings);
        } catch (err) {
            ApiClient.error(err);
        }

        isLoading = false;
    }

    async function save() {
        if (isSaving || !hasChanges) {
            return;
        }

        isSaving = true;

        try {
            const settings = await ApiClient.settings.update(CommonHelper.filterRedactedProps(formSettings));
            setErrors({});
            removeAllToasts();
            init(settings);
            addSuccessToast("Successfully saved cache settings.");
        } catch (err) {
            ApiClient.error(err);
        }

        isSaving = false;
    }

    function ensurePasswordKey(target) {
        if (!target.cache) {
            target.cache = {};
        }

        if (typeof target.cache.password === "undefined") {
            target.cache.password = undefined;
        }
    }

    function init(settings = {}) {
        const cacheSettings = settings?.cache || {};
        const { hasPassword, ...restCache } = cacheSettings;

        formSettings = {
            cache: {
                ...defaultCacheConfig,
                ...restCache,
            },
        };

        ensurePasswordKey(formSettings);

        hasPersistedPassword = !!hasPassword;
        maskPassword = hasPersistedPassword;

        originalFormSettings = JSON.parse(JSON.stringify(formSettings));
    }

    function reset() {
        formSettings = JSON.parse(JSON.stringify(originalFormSettings || {}));
        ensurePasswordKey(formSettings);
        maskPassword = hasPersistedPassword;
    }
</script>

<SettingsSidebar />

<PageWrapper>
    <header class="page-header">
        <nav class="breadcrumbs">
            <div class="breadcrumb-item">Settings</div>
            <div class="breadcrumb-item">{$pageTitle}</div>
        </nav>
    </header>

    <div class="wrapper">
        <form class="panel" autocomplete="off" on:submit|preventDefault={() => save()}>
            <div class="content txt-xl m-b-base">
                <p>Connect an external Redis or Valkey instance to cache API responses.</p>
                <p>This configuration only stores credentials. Applying the cache layer will be handled separately.</p>
            </div>

            {#if isLoading}
                <div class="loader" />
            {:else}
                <Field class="form-field form-field-toggle m-b-sm" name="cache.enabled" let:uniqueId>
                    <input type="checkbox" id={uniqueId} bind:checked={formSettings.cache.enabled} />
                    <label for={uniqueId}>
                        <span class="txt">Enable external cache</span>
                    </label>
                </Field>

                {#if formSettings.cache.enabled}
                    <div transition:slide={{ duration: 150 }}>
                        <div class="grid">
                            <div class="col-lg-4">
                                <Field class="form-field required" name="cache.provider" let:uniqueId>
                                    <label for={uniqueId}>Provider</label>
                                    <ObjectSelect
                                        id={uniqueId}
                                        items={providerOptions}
                                        bind:keyOfSelected={formSettings.cache.provider}
                                    />
                                </Field>
                            </div>

                            <div class="col-lg-5">
                                <Field class="form-field required" name="cache.host" let:uniqueId>
                                    <label for={uniqueId}>Host</label>
                                    <input
                                        type="text"
                                        id={uniqueId}
                                        placeholder="127.0.0.1"
                                        required
                                        bind:value={formSettings.cache.host}
                                    />
                                </Field>
                            </div>

                            <div class="col-lg-3">
                                <Field class="form-field required" name="cache.port" let:uniqueId>
                                    <label for={uniqueId}>Port</label>
                                    <input
                                        type="number"
                                        id={uniqueId}
                                        min="1"
                                        max="65535"
                                        required
                                        bind:value={formSettings.cache.port}
                                    />
                                </Field>
                            </div>

                            <div class="col-lg-4">
                                <Field class="form-field" name="cache.username" let:uniqueId>
                                    <label for={uniqueId}>Username</label>
                                    <input type="text" id={uniqueId} bind:value={formSettings.cache.username} />
                                </Field>
                            </div>

                            <div class="col-lg-4">
                                <Field class="form-field" name="cache.password" let:uniqueId>
                                    <label for={uniqueId}>Password</label>
                                    <RedactedPasswordInput
                                        id={uniqueId}
                                        bind:mask={maskPassword}
                                        bind:value={formSettings.cache.password}
                                    />
                                </Field>
                            </div>

                            <div class="col-lg-4">
                                <Field class="form-field" name="cache.database" let:uniqueId>
                                    <label for={uniqueId}>Database</label>
                                    <input
                                        type="number"
                                        id={uniqueId}
                                        min="0"
                                        bind:value={formSettings.cache.database}
                                    />
                                </Field>
                            </div>

                            <div class="col-lg-12">
                                <Field class="form-field form-field-toggle m-0" name="cache.useTLS" let:uniqueId>
                                    <input type="checkbox" id={uniqueId} bind:checked={formSettings.cache.useTLS} />
                                    <label for={uniqueId}>Use TLS when connecting</label>
                                </Field>
                            </div>

                            <div class="col-lg-12" />
                        </div>
                    </div>
                {/if}

                <div class="flex">
                    <div class="flex-fill" />

                    {#if hasChanges}
                        <button
                            type="button"
                            class="btn btn-transparent btn-hint"
                            disabled={isSaving}
                            on:click={() => reset()}
                        >
                            <span class="txt">Reset</span>
                        </button>
                    {/if}

                    <button
                        type="submit"
                        class="btn btn-expanded"
                        class:btn-loading={isSaving}
                        disabled={!hasChanges || isSaving}
                        on:click={() => save()}
                    >
                        <span class="txt">Save changes</span>
                    </button>
                </div>
            {/if}
        </form>
    </div>
</PageWrapper>

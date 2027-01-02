export interface ResourceMessages {
  record: string;
  records: string;
  new: string;
  edit: string;
  editTitle: string;
  delete: string;
  deleteSelected: string;
  save: string;
  saving: string;
  deleting: string;
  cancel: string;
  actions: string;
  search: string;
  searchPlaceholder: string;
  filterBy: string;
  all: string;
  yes: string;
  no: string;
  loadingResource: string;
  loadingRecords: string;
  selectedCount: string;
  selectAll: string;
  selectRow: string;
  sortBy: string;
  emptyTitle: string;
  emptyDetail: string;
  deleteTitle: string;
  bulkDeleteTitle: string;
  deleteDetail: string;
  bulkDeleteDetail: string;
  requestFailed: string;
  relationLoading: string;
  relationError: string;
  relationEmpty: string;
  actionConfirm: string;
  actionRunning: string;
  actionDone: string;
  fileUpload: string;
  fileUploading: string;
  fileClear: string;
  fileDownload: string;
  fileUploadFailed: string;
  richTextPreview: string;
  richTextPreviewEmpty: string;
  colorClear: string;
  tagsPlaceholder: string;
  decimalPlaceholder: string;
  multiselectPlaceholder: string;
  relationManyPlaceholder: string;
  validation: {
    required: string;
    integer: string;
    number: string;
    json: string;
    email: string;
    url: string;
    date: string;
    time: string;
    decimal: string;
    color: string;
    tagsDuplicate: string;
    tagsMaxCount: string;
    tagsMaxLength: string;
    multiselectOption: string;
    relationManyDuplicate: string;
  };
}

export const RESOURCE_DEFAULT_I18N: Record<"en" | "zh" | "es" | "pt" | "ja", { resource: ResourceMessages }> = {
  en: {
    resource: {
      record: "Record",
      records: "{{label}}s",
      new: "New {{label}}",
      edit: "Edit",
      editTitle: "Edit {{label}}",
      delete: "Delete",
      deleteSelected: "Delete selected",
      save: "Save",
      saving: "Saving…",
      deleting: "Deleting…",
      cancel: "Cancel",
      actions: "Actions",
      search: "Search",
      searchPlaceholder: "Search {{plural}}",
      filterBy: "Filter by {{field}}",
      all: "All",
      yes: "Yes",
      no: "No",
      loadingResource: "Loading resource",
      loadingRecords: "Loading records",
      selectedCount: "{{count}} selected",
      selectAll: "Select all records",
      selectRow: "Select {{id}}",
      sortBy: "Sort by {{field}}",
      emptyTitle: "No {{plural}} found",
      emptyDetail: "Adjust the search or filters, or create the first record.",
      deleteTitle: "Delete {{label}}?",
      bulkDeleteTitle: "Delete {{count}} records?",
      deleteDetail: "This record is removed permanently.",
      bulkDeleteDetail: "The selected records are removed permanently.",
      requestFailed: "The request failed. Try again.",
      relationLoading: "Loading options…",
      relationError: "Failed to load options",
      relationEmpty: "No options available",
      actionConfirm: "Run {{label}}?",
      actionRunning: "Running…",
      actionDone: "{{label}} completed",
      fileUpload: "Upload file",
      fileUploading: "Uploading…",
      fileClear: "Clear",
      fileDownload: "Download",
      fileUploadFailed: "File upload failed.",
      richTextPreview: "Preview",
      richTextPreviewEmpty: "Save to preview sanitized HTML.",
      colorClear: "Clear",
      tagsPlaceholder: "Separate tags with commas",
      decimalPlaceholder: "0.00",
      multiselectPlaceholder: "Select options",
      relationManyPlaceholder: "Select one or more options",
      validation: {
        required: "{{field}} is required.",
        integer: "{{field}} must be a whole number.",
        number: "{{field}} must be a number.",
        json: "{{field}} must be valid JSON.",
        email: "{{field}} must be a valid email address.",
        url: "{{field}} must be a valid http or https URL.",
        date: "{{field}} must use the YYYY-MM-DD date format.",
        time: "{{field}} must use 24-hour HH:MM or HH:MM:SS format.",
        decimal: "{{field}} must be a decimal with up to 18 integer digits and 6 fractional digits.",
        color: "{{field}} must be a hex color such as #1a2b3c.",
        tagsDuplicate: "{{field}} cannot contain duplicate tags.",
        tagsMaxCount: "{{field}} can contain at most 32 tags.",
        tagsMaxLength: "Each tag in {{field}} can contain at most 50 characters.",
        multiselectOption: "{{field}} contains an invalid option.",
        relationManyDuplicate: "{{field}} cannot contain duplicate selections.",
      },
    },
  },
  zh: {
    resource: {
      record: "记录",
      records: "{{label}}",
      new: "新建{{label}}",
      edit: "编辑",
      editTitle: "编辑{{label}}",
      delete: "删除",
      deleteSelected: "删除所选",
      save: "保存",
      saving: "正在保存…",
      deleting: "正在删除…",
      cancel: "取消",
      actions: "操作",
      search: "搜索",
      searchPlaceholder: "搜索{{plural}}",
      filterBy: "按{{field}}筛选",
      all: "全部",
      yes: "是",
      no: "否",
      loadingResource: "正在加载资源",
      loadingRecords: "正在加载记录",
      selectedCount: "已选 {{count}} 项",
      selectAll: "全选记录",
      selectRow: "选择 {{id}}",
      sortBy: "按{{field}}排序",
      emptyTitle: "未找到{{plural}}",
      emptyDetail: "请调整搜索或筛选条件，或创建第一条记录。",
      deleteTitle: "删除{{label}}？",
      bulkDeleteTitle: "删除这 {{count}} 条记录？",
      deleteDetail: "此记录将被永久删除。",
      bulkDeleteDetail: "所选记录将被永久删除。",
      requestFailed: "请求失败，请重试。",
      relationLoading: "正在加载选项…",
      relationError: "加载选项失败",
      relationEmpty: "暂无可选项",
      actionConfirm: "确认执行{{label}}？",
      actionRunning: "正在执行…",
      actionDone: "{{label}}已完成",
      fileUpload: "上传文件",
      fileUploading: "正在上传…",
      fileClear: "清除",
      fileDownload: "下载",
      fileUploadFailed: "文件上传失败。",
      richTextPreview: "预览",
      richTextPreviewEmpty: "保存后可预览净化后的 HTML。",
      colorClear: "清除",
      tagsPlaceholder: "使用逗号分隔标签",
      decimalPlaceholder: "0.00",
      multiselectPlaceholder: "选择选项",
      relationManyPlaceholder: "选择一项或多项",
      validation: {
        required: "{{field}}为必填项。",
        integer: "{{field}}必须是整数。",
        number: "{{field}}必须是数字。",
        json: "{{field}}必须是有效的 JSON。",
        email: "{{field}}必须是有效的电子邮箱地址。",
        url: "{{field}}必须是有效的 http 或 https 链接。",
        date: "{{field}}必须使用 YYYY-MM-DD 日期格式。",
        time: "{{field}}必须使用 24 小时制 HH:MM 或 HH:MM:SS 格式。",
        decimal: "{{field}}必须是最多 18 位整数和 6 位小数的十进制数。",
        color: "{{field}}必须是十六进制颜色，例如 #1a2b3c。",
        tagsDuplicate: "{{field}}不能包含重复标签。",
        tagsMaxCount: "{{field}}最多包含 32 个标签。",
        tagsMaxLength: "{{field}}中的每个标签最多 50 个字符。",
        multiselectOption: "{{field}}包含无效选项。",
        relationManyDuplicate: "{{field}}不能包含重复选项。",
      },
    },
  },
  es: {
    resource: {
      record: "Registro",
      records: "{{label}}s",
      new: "Nuevo {{label}}",
      edit: "Editar",
      editTitle: "Editar {{label}}",
      delete: "Eliminar",
      deleteSelected: "Eliminar seleccionados",
      save: "Guardar",
      saving: "Guardando…",
      deleting: "Eliminando…",
      cancel: "Cancelar",
      actions: "Acciones",
      search: "Buscar",
      searchPlaceholder: "Buscar {{plural}}",
      filterBy: "Filtrar por {{field}}",
      all: "Todos",
      yes: "Sí",
      no: "No",
      loadingResource: "Cargando recurso",
      loadingRecords: "Cargando registros",
      selectedCount: "{{count}} seleccionados",
      selectAll: "Seleccionar todos los registros",
      selectRow: "Seleccionar {{id}}",
      sortBy: "Ordenar por {{field}}",
      emptyTitle: "No se encontraron {{plural}}",
      emptyDetail: "Ajusta la búsqueda o los filtros, o crea el primer registro.",
      deleteTitle: "¿Eliminar {{label}}?",
      bulkDeleteTitle: "¿Eliminar {{count}} registros?",
      deleteDetail: "Este registro se eliminará de forma permanente.",
      bulkDeleteDetail: "Los registros seleccionados se eliminarán de forma permanente.",
      requestFailed: "La solicitud falló. Inténtalo de nuevo.",
      relationLoading: "Cargando opciones…",
      relationError: "No se pudieron cargar las opciones",
      relationEmpty: "No hay opciones disponibles",
      actionConfirm: "¿Ejecutar {{label}}?",
      actionRunning: "Ejecutando…",
      actionDone: "{{label}} completado",
      fileUpload: "Subir archivo",
      fileUploading: "Subiendo…",
      fileClear: "Quitar",
      fileDownload: "Descargar",
      fileUploadFailed: "Error al subir el archivo.",
      richTextPreview: "Vista previa",
      richTextPreviewEmpty: "Guarda para previsualizar el HTML saneado.",
      colorClear: "Quitar",
      tagsPlaceholder: "Separa las etiquetas con comas",
      decimalPlaceholder: "0.00",
      multiselectPlaceholder: "Selecciona opciones",
      relationManyPlaceholder: "Selecciona una o más opciones",
      validation: {
        required: "{{field}} es obligatorio.",
        integer: "{{field}} debe ser un número entero.",
        number: "{{field}} debe ser un número.",
        json: "{{field}} debe ser un JSON válido.",
        email: "{{field}} debe ser una dirección de correo válida.",
        url: "{{field}} debe ser una URL http o https válida.",
        date: "{{field}} debe usar el formato de fecha YYYY-MM-DD.",
        time: "{{field}} debe usar el formato de 24 horas HH:MM o HH:MM:SS.",
        decimal: "{{field}} debe ser un decimal con hasta 18 dígitos enteros y 6 decimales.",
        color: "{{field}} debe ser un color hexadecimal como #1a2b3c.",
        tagsDuplicate: "{{field}} no puede contener etiquetas duplicadas.",
        tagsMaxCount: "{{field}} puede contener como máximo 32 etiquetas.",
        tagsMaxLength: "Cada etiqueta en {{field}} puede tener como máximo 50 caracteres.",
        multiselectOption: "{{field}} contiene una opción no válida.",
        relationManyDuplicate: "{{field}} no puede contener selecciones duplicadas.",
      },
    },
  },
  pt: {
    resource: {
      record: "Registro",
      records: "{{label}}s",
      new: "Novo {{label}}",
      edit: "Editar",
      editTitle: "Editar {{label}}",
      delete: "Excluir",
      deleteSelected: "Excluir selecionados",
      save: "Salvar",
      saving: "Salvando…",
      deleting: "Excluindo…",
      cancel: "Cancelar",
      actions: "Ações",
      search: "Buscar",
      searchPlaceholder: "Buscar {{plural}}",
      filterBy: "Filtrar por {{field}}",
      all: "Todos",
      yes: "Sim",
      no: "Não",
      loadingResource: "Carregando recurso",
      loadingRecords: "Carregando registros",
      selectedCount: "{{count}} selecionados",
      selectAll: "Selecionar todos os registros",
      selectRow: "Selecionar {{id}}",
      sortBy: "Ordenar por {{field}}",
      emptyTitle: "Nenhum {{plural}} encontrado",
      emptyDetail: "Ajuste a busca ou os filtros, ou crie o primeiro registro.",
      deleteTitle: "Excluir {{label}}?",
      bulkDeleteTitle: "Excluir {{count}} registros?",
      deleteDetail: "Este registro será removido permanentemente.",
      bulkDeleteDetail: "Os registros selecionados serão removidos permanentemente.",
      requestFailed: "A solicitação falhou. Tente novamente.",
      relationLoading: "Carregando opções…",
      relationError: "Falha ao carregar opções",
      relationEmpty: "Nenhuma opção disponível",
      actionConfirm: "Executar {{label}}?",
      actionRunning: "Executando…",
      actionDone: "{{label}} concluído",
      fileUpload: "Enviar arquivo",
      fileUploading: "Enviando…",
      fileClear: "Limpar",
      fileDownload: "Baixar",
      fileUploadFailed: "Falha ao enviar o arquivo.",
      richTextPreview: "Pré-visualização",
      richTextPreviewEmpty: "Salve para pré-visualizar o HTML higienizado.",
      colorClear: "Limpar",
      tagsPlaceholder: "Separe as tags por vírgula",
      decimalPlaceholder: "0.00",
      multiselectPlaceholder: "Selecione opções",
      relationManyPlaceholder: "Selecione uma ou mais opções",
      validation: {
        required: "{{field}} é obrigatório.",
        integer: "{{field}} deve ser um número inteiro.",
        number: "{{field}} deve ser um número.",
        json: "{{field}} deve ser um JSON válido.",
        email: "{{field}} deve ser um endereço de e-mail válido.",
        url: "{{field}} deve ser uma URL http ou https válida.",
        date: "{{field}} deve usar o formato de data YYYY-MM-DD.",
        time: "{{field}} deve usar o formato 24 horas HH:MM ou HH:MM:SS.",
        decimal: "{{field}} deve ser um decimal com até 18 dígitos inteiros e 6 casas decimais.",
        color: "{{field}} deve ser uma cor hexadecimal como #1a2b3c.",
        tagsDuplicate: "{{field}} não pode conter tags duplicadas.",
        tagsMaxCount: "{{field}} pode conter no máximo 32 tags.",
        tagsMaxLength: "Cada tag em {{field}} pode ter no máximo 50 caracteres.",
        multiselectOption: "{{field}} contém uma opção inválida.",
        relationManyDuplicate: "{{field}} não pode conter seleções duplicadas.",
      },
    },
  },
  ja: {
    resource: {
      record: "レコード",
      records: "{{label}}",
      new: "新規{{label}}",
      edit: "編集",
      editTitle: "{{label}}を編集",
      delete: "削除",
      deleteSelected: "選択項目を削除",
      save: "保存",
      saving: "保存中…",
      deleting: "削除中…",
      cancel: "キャンセル",
      actions: "操作",
      search: "検索",
      searchPlaceholder: "{{plural}}を検索",
      filterBy: "{{field}}で絞り込み",
      all: "すべて",
      yes: "はい",
      no: "いいえ",
      loadingResource: "リソースを読み込み中",
      loadingRecords: "レコードを読み込み中",
      selectedCount: "{{count}} 件選択中",
      selectAll: "すべてのレコードを選択",
      selectRow: "{{id}}を選択",
      sortBy: "{{field}}で並び替え",
      emptyTitle: "{{plural}}が見つかりません",
      emptyDetail: "検索やフィルター条件を調整するか、最初のレコードを作成してください。",
      deleteTitle: "{{label}}を削除しますか？",
      bulkDeleteTitle: "{{count}} 件のレコードを削除しますか？",
      deleteDetail: "このレコードは完全に削除されます。",
      bulkDeleteDetail: "選択したレコードは完全に削除されます。",
      requestFailed: "リクエストに失敗しました。もう一度お試しください。",
      relationLoading: "選択肢を読み込み中…",
      relationError: "選択肢の読み込みに失敗しました",
      relationEmpty: "選択肢がありません",
      actionConfirm: "{{label}}を実行しますか？",
      actionRunning: "実行中…",
      actionDone: "{{label}}が完了しました",
      fileUpload: "ファイルをアップロード",
      fileUploading: "アップロード中…",
      fileClear: "クリア",
      fileDownload: "ダウンロード",
      fileUploadFailed: "ファイルのアップロードに失敗しました。",
      richTextPreview: "プレビュー",
      richTextPreviewEmpty: "保存するとサニタイズ済み HTML をプレビューできます。",
      colorClear: "クリア",
      tagsPlaceholder: "カンマ区切りでタグを入力",
      decimalPlaceholder: "0.00",
      multiselectPlaceholder: "オプションを選択",
      relationManyPlaceholder: "1 つ以上選択してください",
      validation: {
        required: "{{field}}は必須です。",
        integer: "{{field}}は整数で入力してください。",
        number: "{{field}}は数値で入力してください。",
        json: "{{field}}は有効な JSON で入力してください。",
        email: "{{field}}は有効なメールアドレスを入力してください。",
        url: "{{field}}は有効な http または https の URL を入力してください。",
        date: "{{field}}は YYYY-MM-DD 形式で入力してください。",
        time: "{{field}}は 24 時間形式の HH:MM または HH:MM:SS で入力してください。",
        decimal: "{{field}}は整数部 18 桁以下、小数部 6 桁以下の 10 進数で入力してください。",
        color: "{{field}}は #1a2b3c のような 16 進カラーで入力してください。",
        tagsDuplicate: "{{field}}に重複するタグは指定できません。",
        tagsMaxCount: "{{field}}に指定できるタグは最大 32 件です。",
        tagsMaxLength: "{{field}}の各タグは最大 50 文字です。",
        multiselectOption: "{{field}}に無効なオプションが含まれています。",
        relationManyDuplicate: "{{field}}に重複する選択は指定できません。",
      },
    },
  },
};

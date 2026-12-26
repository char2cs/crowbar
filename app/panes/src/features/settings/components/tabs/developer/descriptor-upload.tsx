interface DescriptorUploadProps {
  uploading: boolean
  onUpload: (file: File) => void
}

export function DescriptorUpload({ uploading, onUpload }: DescriptorUploadProps) {
  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.currentTarget.files?.[0]
    event.currentTarget.value = ''
    if (file) onUpload(file)
  }

  return (
    <>
      <label className="ui-font ui-text-sm mx-1 inline-flex cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-foreground">
        {uploading ? 'Adding agent…' : 'Upload agent descriptor'}
        <input
          type="file"
          accept=".yaml,.yml,application/yaml,text/yaml"
          className="sr-only"
          disabled={uploading}
          onChange={handleChange}
        />
      </label>
      <p className="ui-font ui-text-xs px-1 text-muted-foreground">
        Upload a YAML descriptor with a unique provider ID. Its CLI must be installed separately.
      </p>
    </>
  )
}

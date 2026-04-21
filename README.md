# Google Drive Sync

Ferramenta de sincronização bidirecional entre uma pasta local e o Google Drive.

## Instalação

### Pré-requisitos

- Go 1.19+ (ou use o binário pré-compilado)
- Credenciais do Google Cloud

### Criar credenciais Google

1. Acesse [Google Cloud Console](https://console.cloud.google.com/)
2. Crie um novo projeto
3. Vá em **APIs e serviços** → **Biblioteca**
4. Pesquise e habilite **Google Drive API**
5. Vá em **Credenciais** → **Criar credenciais** → **ID do cliente OAuth**
6. Selecione **Aplicativo de desktop**
7. Baixe o arquivo JSON
8. Renomeie para `credentials.json` e coloque na pasta `app/`

## Configuração

Edite `config.yaml` conforme suas necessidades:

```yaml
local_path: "./data"         # Pasta local a sincronizar
drive_folder: "Backup"      # Nome da pasta no Google Drive
sync_interval: 300          # Intervalo em segundos (para modo watch)
watch_mode: false          # Não alterar manualment
conflict_resolution: "newest" # newest, local, remote
ignore_patterns:
  - "*.tmp"
  - "*.log"
  - ".DS_Store"
  - ".git/*"
  - "node_modules/*"
```

## Uso

### Iniciar autenticação

```bash
cd app
./gdrive-sync init
```

1. Abra o URL exibido no navegador
2. Autorize o aplicativo
3. Copie o código exibido
4. Cole no terminal

### Sincronização única

```bash
./gdrive-sync sync
```

### Modo contínua (watch)

```bash
./gdrive-sync watch
```

Sincroniza automaticamente quando detecta mudanças na pasta local.

### Verificar status

```bash
./gdrive-sync status
```

## Opções

| Flag | Descrição | Padrão |
|------|-----------|-------|
| `-config` | Arquivo de configuração | `config.yaml` |
| `-credentials` | Arquivo de credenciais | `credentials.json` |
| `-token` | Arquivo de token | `token.json` |
| `-state` | Arquivo de estado | `state.yaml` |
| `-v` | Saída detalhada | `false` |

## Resolução de conflitos

O campo `conflict_resolution` em `config.yaml` define a ação quando um arquivo foi modificado em ambos os lados:

- `newest` - Usa a versão mais recente
- `local` - Sempre usa a versão local
- `remote` - Sempre usa a versão do Drive
- `ask` - Pergunta (não implementado)

## Funcionamento

1. Na inicialização, cria/obtem a pasta no Drive com o nome especificado
2. Lista todos os arquivos da pasta local
3. Lista todos os arquivos do Drive
4. Compara por caminho e hash MD5
5. Para cada arquivo:
   - Só existe no local → Upload
   - Só existe no Drive → Download
   - Existe em ambos e diferente → Usa a política de resolução de conflitos
   - Igual → Ignora

## Arquivos gerados

| Arquivo | Descrição |
|--------|----------|
| `token.json` | Token de acesso OAuth |
| `state.yaml` | Cache dos arquivos do Drive |

## Limitations

- Não deleta arquivos automaticamente (precisa implementar)
- Não suporta múltiplas pastas
- Não suporta service account

## Troubleshooting

### Token expirado

Delete `token.json` e execute `init` novamente.

### Credenciais inválidas

Verifique se o `credentials.json` está correto e se a Google Drive API está habilitada.

## Licença

MIT
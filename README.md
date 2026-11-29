# smarthome-gitops

Сервис оповещений `alerts` платформы «СмартДом» и его доставка в кластер по модели GitOps.

| Путь | Содержимое |
| --- | --- |
| `app/` | исходный код сервиса на Go, тесты, Dockerfile |
| `infra/` | манифесты Deployment и Service; за каталогом следит Argo CD |
| `argocd/` | описания Application основного и промышленного контуров |
| `policy/` | правила conftest (Rego) и их тесты |
| `.github/workflows/ci.yml` | тесты, проверка политик, образ в GHCR с тегом SHA, новый тег в `infra/`, pull request в infra-репозиторий |
| `.github/workflows/policy.yml` | проверка изменений `infra/` и `policy/`, внесённых вручную |

Образ: `ghcr.io/batveta/alerts:<SHA коммита>`.
Манифесты промышленного контура: [smarthome-gitops-infra](https://github.com/batveta/smarthome-gitops-infra).

## Путь коммита

```text
push в app/ -> тесты и политики -> образ в GHCR -> коммит бота в infra/ -> автосинк Argo CD (gitops27)
                                              \-> pull request в infra-репозиторий -> слияние человеком
                                                  -> Argo CD -> canary 10 % -> пауза -> 100 % (gitops27-prod)
```

Откат выпуска выполняется командой `git revert` коммита, изменившего манифест.

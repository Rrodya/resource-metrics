# Проект для просмотра метрик в Kubernetes

- Для начала работы нужно установить в кластер `metrics-server`

`kubectl apply -f https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml`

При локальном запуске `metrics-server` пытается собрать с `kubelet`'ов метрики на всех нода (докер контейнеров). Но в Kind по умолчаниюю они используют самоподписанные сертификты, и `metrics-server` по умолчанию строгий - отказывается подключаться без проверки сертификатов.

Для этого нужно добавить флаг:

`kubectl patch deployment metrics-server -n kube-system --type='json' -p='[{"op": "add", "path": "/spec/template/spec/containers/0/args/-", "value": "--kubelet-insecure-tls"}]'`

Посмотреть логи деплоймента:

`kubectl logs -n kube-system deployment/metrics-server`

- Далее для тестирования нужны поды с нагрузкой, в `./test-deployment.yaml` создаются namespace и deployments

- Для работы CLI будет принимать флаги: 
    - `--namespace` ("default")
    - `--resource` (cpu or memory)
    - `--top` (N, по умолчанию 5)
    - `--sort` (desc or asc, default by desc)
#!/bin/sh

name="aitask-backend"
base_dir="/app"
env=$2
log_dir="/app/logs/aitask-backend"
log_file="${log_dir}/app.log"

start(){
  if [[ -f ${name}.pid ]]; then
    port_id=$(/sbin/ss -tnlp | grep $(cat ${name}.pid) | grep -v grep | wc -l)
  else
    port_id=0
  fi
  if [[ ${port_id} -ne 0 ]];then
    echo "服务已经启动，请勿重新启动" && exit 0
  fi

  # 创建日志目录
  mkdir -p ${log_dir}

  # 启动服务并将日志输出到文件
  nohup bin/${name} -config config.${env}.yaml >> ${log_file} 2>&1 &
  echo $! > ${name}.pid

  echo "启动完毕，pid:$(cat ${name}.pid)"
  echo "日志文件: ${log_file}"
}


stop(){
  if [[ -e ${name}.pid ]];then
    cat ${name}.pid |xargs kill -15 && sleep 5
  else
    touch ${name}.pid
  fi

  sleep 1
  status_id=$(ps -ef | grep ${name} | grep -v grep | wc -l)
  if [[ ${status_id} == 1 ]];then
    cat ${name}.pid |xargs kill -9 && sleep 2
  fi
}

status(){
  if [[ -f ${name}.pid ]]; then
    port_id=$(/sbin/ss -tnlp | grep $(cat ${name}.pid) | grep -v grep | wc -l)
  else
    port_id=0
  fi
  if [[ ${port_id} -ne 0 ]];then
    echo "服务正常启动"
  else
    echo "服务未启动"
  fi
}


if [[ $1 == "start" ]];then
  start
elif [[ $1 == "stop" ]];then
  stop
elif [[ $1 == "restart" ]];then
  stop && start
elif [[ $1 == "status" ]];then
  status
elif [[ ! -n $1 ]];then
  echo "接受参数: start | stop | restart | status"
fi

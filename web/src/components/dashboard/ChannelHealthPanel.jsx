import React, { useState, useEffect, useCallback } from 'react';
import { Card, Table, Tag, Progress, Button, Empty } from '@douyinfe/semi-ui';
import { Activity, RefreshCw } from 'lucide-react';
import { API } from '../../helpers/api';

const ChannelHealthPanel = ({ CARD_PROPS, FLEX_CENTER_GAP2, t }) => {
  const [healthData, setHealthData] = useState([]);
  const [loading, setLoading] = useState(false);

  const fetchHealth = useCallback(async () => {
    setLoading(true);
    try {
      const res = await API.get('/api/channel/health');
      if (res.data.success) {
        setHealthData(res.data.data || []);
      }
    } catch (e) {
      // ignore
    }
    setLoading(false);
  }, []);

  useEffect(() => {
    fetchHealth();
    const timer = setInterval(fetchHealth, 30000);
    return () => clearInterval(timer);
  }, [fetchHealth]);

  const getScoreColor = (score) => {
    if (score >= 0.8) return 'green';
    if (score >= 0.5) return 'orange';
    return 'red';
  };

  const getBillingTag = (type) => {
    if (type === 1) {
      return <Tag color='blue' size='small'>{t('订阅制')}</Tag>;
    }
    return <Tag color='grey' size='small'>{t('按量计费')}</Tag>;
  };

  const columns = [
    {
      title: t('渠道名称'),
      dataIndex: 'channel_name',
      key: 'channel_name',
      render: (text, record) => (
        <span>
          {text || `#${record.channel_id}`}
        </span>
      ),
    },
    {
      title: t('计费类型'),
      dataIndex: 'billing_type',
      key: 'billing_type',
      render: (val) => getBillingTag(val),
      width: 100,
    },
    {
      title: t('健康分数'),
      dataIndex: 'health_score',
      key: 'health_score',
      render: (val) => (
        <Progress
          percent={Math.round(val * 100)}
          stroke={getScoreColor(val)}
          size='small'
          showInfo
          style={{ width: 120 }}
        />
      ),
      sorter: (a, b) => a.health_score - b.health_score,
      defaultSortOrder: 'ascend',
      width: 180,
    },
    {
      title: t('错误率'),
      dataIndex: 'error_rate',
      key: 'error_rate',
      render: (val) => (
        <span style={{ color: val > 0.3 ? 'var(--semi-color-danger)' : 'inherit' }}>
          {(val * 100).toFixed(1)}%
        </span>
      ),
      sorter: (a, b) => a.error_rate - b.error_rate,
      width: 100,
    },
    {
      title: t('平均延迟'),
      dataIndex: 'avg_latency_ms',
      key: 'avg_latency_ms',
      render: (val) => `${val}ms`,
      sorter: (a, b) => a.avg_latency_ms - b.avg_latency_ms,
      width: 110,
    },
    {
      title: 'RPM',
      dataIndex: 'current_rpm',
      key: 'current_rpm',
      sorter: (a, b) => a.current_rpm - b.current_rpm,
      width: 80,
    },
    {
      title: t('请求数'),
      dataIndex: 'request_count',
      key: 'request_count',
      sorter: (a, b) => a.request_count - b.request_count,
      width: 90,
    },
  ];

  return (
    <Card
      {...CARD_PROPS}
      className='!rounded-2xl'
      title={
        <div className='flex items-center justify-between w-full'>
          <div className={FLEX_CENTER_GAP2}>
            <Activity size={16} />
            {t('渠道健康监控')}
          </div>
          <Button
            icon={<RefreshCw size={14} />}
            size='small'
            theme='borderless'
            onClick={fetchHealth}
            loading={loading}
          />
        </div>
      }
    >
      {healthData.length > 0 ? (
        <Table
          columns={columns}
          dataSource={healthData}
          rowKey='channel_id'
          pagination={false}
          size='small'
          loading={loading}
        />
      ) : (
        <Empty
          description={t('暂无健康数据，请等待请求产生后刷新')}
        />
      )}
    </Card>
  );
};

export default ChannelHealthPanel;

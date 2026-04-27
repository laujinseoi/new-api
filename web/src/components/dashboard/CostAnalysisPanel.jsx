import React, { useState, useEffect, useCallback } from 'react';
import { Card, Table, Tag, Select, Empty } from '@douyinfe/semi-ui';
import { DollarSign } from 'lucide-react';
import { API } from '../../helpers/api';

const CostAnalysisPanel = ({ CARD_PROPS, FLEX_CENTER_GAP2, t }) => {
  const [costData, setCostData] = useState([]);
  const [loading, setLoading] = useState(false);
  const [days, setDays] = useState(7);

  const fetchCostData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await API.get('/api/channel/cost_analysis', { params: { days } });
      if (res.data.success) {
        setCostData(res.data.data || []);
      }
    } catch (e) {
      // ignore
    }
    setLoading(false);
  }, [days]);

  useEffect(() => {
    fetchCostData();
  }, [fetchCostData]);

  const renderQuota = (val) => {
    if (val >= 1000000) return `${(val / 1000000).toFixed(2)}M`;
    if (val >= 1000) return `${(val / 1000).toFixed(1)}K`;
    return String(val);
  };

  const columns = [
    {
      title: t('渠道名称'),
      dataIndex: 'channel_name',
      key: 'channel_name',
      render: (text, record) => text || `#${record.channel_id}`,
    },
    {
      title: t('计费类型'),
      dataIndex: 'billing_type',
      key: 'billing_type',
      render: (val) => val === 1
        ? <Tag color='blue' size='small'>{t('订阅制')}</Tag>
        : <Tag color='grey' size='small'>{t('按量计费')}</Tag>,
      width: 100,
    },
    {
      title: t('总消耗'),
      dataIndex: 'total_quota',
      key: 'total_quota',
      render: renderQuota,
      sorter: (a, b) => a.total_quota - b.total_quota,
      defaultSortOrder: 'descend',
    },
    {
      title: t('请求次数'),
      dataIndex: 'request_count',
      key: 'request_count',
      sorter: (a, b) => a.request_count - b.request_count,
    },
    {
      title: t('平均成本'),
      dataIndex: 'avg_quota',
      key: 'avg_quota',
      render: renderQuota,
      sorter: (a, b) => a.avg_quota - b.avg_quota,
    },
  ];

  const dayOptions = [
    { value: 1, label: '1d' },
    { value: 7, label: '7d' },
    { value: 30, label: '30d' },
    { value: 90, label: '90d' },
  ];

  return (
    <Card
      {...CARD_PROPS}
      className='!rounded-2xl'
      title={
        <div className='flex items-center justify-between w-full'>
          <div className={FLEX_CENTER_GAP2}>
            <DollarSign size={16} />
            {t('成本分析')}
          </div>
          <Select
            value={days}
            onChange={setDays}
            optionList={dayOptions}
            size='small'
            style={{ width: 80 }}
          />
        </div>
      }
    >
      {costData.length > 0 ? (
        <Table
          columns={columns}
          dataSource={costData}
          rowKey='channel_id'
          pagination={false}
          size='small'
          loading={loading}
        />
      ) : (
        <Empty description={t('暂无健康数据，请等待请求产生后刷新')} />
      )}
    </Card>
  );
};

export default CostAnalysisPanel;

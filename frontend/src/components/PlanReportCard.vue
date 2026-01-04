<template>
  <view class="report-card">
    <view class="report-header">
      <text class="report-title">计划报告</text>
      <text class="report-slogan">AI Analysis</text>
    </view>

    <!-- AI 深度分析 -->
    <view class="analysis-section" v-if="report.aiAnalysis">
      <view class="section-label">
        <text class="icon">🤖</text>
        <text class="label-text">深度分析</text>
      </view>
      <view class="analysis-content">
        <text class="analysis-text">{{ report.aiAnalysis }}</text>
      </view>
    </view>

    <!-- 行业数据对比 -->
    <view class="stats-section" v-if="report.industryStats && report.industryStats.length">
      <view class="section-label">
        <text class="icon">📊</text>
        <text class="label-text">数据洞察</text>
      </view>
      <view class="stats-grid">
        <view v-for="(stat, index) in report.industryStats" :key="index" class="stat-item">
          <text class="stat-value">
            {{ stat.value }}
            <text v-if="stat.unit" class="stat-unit">{{ stat.unit }}</text>
          </text>
          <text class="stat-label">{{ stat.label }}</text>
          <text class="stat-desc" v-if="stat.description">{{ stat.description }}</text>
        </view>
      </view>
    </view>

    <!-- 基础内容 (Fallback) -->
    <view v-else-if="report.content" class="base-content">
      <text class="content-text">{{ report.content }}</text>
    </view>

    <view v-if="report.tokenUsed > 0" class="report-footer">
      <text class="token-usage">Token消耗: {{ report.tokenUsed }}</text>
    </view>
  </view>
</template>

<script setup lang="ts">
  import type { PlanReport } from '@/types'

  defineProps<{
    report: PlanReport
  }>()
</script>

<style scoped>
  .report-card {
    background: white;
    border-radius: 24rpx;
    padding: 30rpx;
    margin-bottom: 20rpx;
    box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.05);
    overflow: hidden;
    position: relative;
  }

  .report-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 30rpx;
    padding-bottom: 20rpx;
    border-bottom: 1rpx solid #f0f0f0;
  }

  .report-title {
    font-size: 32rpx;
    font-weight: bold;
    color: #333;
  }

  .report-slogan {
    font-size: 24rpx;
    color: #667eea;
    font-weight: 600;
    background: rgba(102, 126, 234, 0.1);
    padding: 4rpx 12rpx;
    border-radius: 8rpx;
  }

  /* Common Section Label */
  .section-label {
    display: flex;
    align-items: center;
    margin-bottom: 20rpx;
    gap: 10rpx;
  }

  .icon {
    font-size: 32rpx;
  }

  .label-text {
    font-size: 28rpx;
    font-weight: 600;
    color: #333;
  }

  /* Analysis Section */
  .analysis-section {
    margin-bottom: 40rpx;
  }

  .analysis-content {
    background: #f8f9fa;
    border-radius: 16rpx;
    padding: 24rpx;
  }

  .analysis-text {
    font-size: 28rpx;
    color: #555;
    line-height: 1.7;
    white-space: pre-wrap;
  }

  /* Stats Section */
  .stats-section {
    margin-bottom: 20rpx;
  }

  .stats-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 20rpx;
  }

  .stat-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    background: #fcfcfc;
    padding: 20rpx 10rpx;
    border-radius: 16rpx;
    border: 1rpx solid #f0f0f0;
  }

  .stat-value {
    font-size: 36rpx;
    font-weight: bold;
    color: #333;
    margin-bottom: 8rpx;
  }

  .stat-unit {
    font-size: 24rpx;
    font-weight: normal;
    color: #888;
    margin-left: 4rpx;
  }

  .stat-label {
    font-size: 24rpx;
    color: #666;
    margin-bottom: 8rpx;
  }

  .stat-desc {
    font-size: 20rpx;
    color: #999;
    line-height: 1.2;
  }

  .base-content {
    background: #f5f5f5;
    padding: 20rpx;
    border-radius: 12rpx;
    margin-bottom: 20rpx;
  }

  .content-text {
    font-size: 28rpx;
    color: #666;
    line-height: 1.6;
  }

  .report-footer {
    text-align: right;
    margin-top: 20rpx;
  }

  .token-usage {
    font-size: 22rpx;
    color: #ccc;
  }
</style>
